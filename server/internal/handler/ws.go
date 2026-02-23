package handler

import (
	"context"
	"encoding/json"
	"log"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"lucky-vibes/server/internal/game"
	"lucky-vibes/server/internal/lobby"
	"lucky-vibes/server/internal/protocol"
)

const (
	pingInterval = 30 * time.Second
	pongTimeout  = 10 * time.Second
)

// Hub manages all WebSocket connections grouped by game code.
type Hub struct {
	mu      sync.RWMutex
	manager *lobby.Manager
	conns   map[string]map[*wsConn]bool // gameCode -> set of connections
	rng     *rand.Rand
	rngMu   sync.Mutex
}

type wsConn struct {
	conn     *websocket.Conn
	playerID string
	gameCode string
	cancel   context.CancelFunc
}

func NewHub(manager *lobby.Manager) *Hub {
	return &Hub{
		manager: manager,
		conns:   make(map[string]map[*wsConn]bool),
		rng:     rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
}

func (h *Hub) HandleWS(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	playerID := r.URL.Query().Get("playerId")

	g := h.manager.GetGame(code)
	if g == nil {
		http.Error(w, "game not found", http.StatusNotFound)
		return
	}

	g.Lock()
	p := g.PlayerByID(playerID)
	if p == nil {
		g.Unlock()
		http.Error(w, "player not in game", http.StatusForbidden)
		return
	}
	p.Connected = true
	g.Version++
	g.Unlock()

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		log.Printf("ws accept: %v", err)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	wsc := &wsConn{conn: conn, playerID: playerID, gameCode: code, cancel: cancel}

	h.mu.Lock()
	if h.conns[code] == nil {
		h.conns[code] = make(map[*wsConn]bool)
	}
	h.conns[code][wsc] = true
	h.mu.Unlock()

	// Send initial state
	h.sendGameState(wsc, g)

	// Broadcast updated player list (connected status changed)
	h.broadcastGameState(code, g)

	// Start ping keepalive
	go h.pingLoop(ctx, wsc)

	// Read pump (blocks until connection closes)
	h.readPump(ctx, wsc, g)

	// Cleanup on disconnect
	cancel()

	h.mu.Lock()
	delete(h.conns[code], wsc)
	h.mu.Unlock()

	g.Lock()
	// Player may have been removed (left or kicked) — only update if still present
	if p := g.PlayerByID(playerID); p != nil {
		p.Connected = false
		g.Version++
	}
	g.Unlock()

	h.broadcastGameState(code, g)
	h.removeGameIfDone(code, g)
	conn.Close(websocket.StatusNormalClosure, "")
}

func (h *Hub) pingLoop(ctx context.Context, wsc *wsConn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, pongTimeout)
			err := wsc.conn.Ping(pingCtx)
			cancel()
			if err != nil {
				// Pong not received — close connection to trigger cleanup
				wsc.cancel()
				wsc.conn.Close(websocket.StatusGoingAway, "ping timeout")
				return
			}
		}
	}
}

func (h *Hub) readPump(ctx context.Context, wsc *wsConn, g *game.Game) {
	for {
		_, data, err := wsc.conn.Read(ctx)
		if err != nil {
			return
		}

		var msg protocol.ClientMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			h.sendError(wsc, "invalid message format")
			continue
		}

		action := game.Action{
			Type:         msg.Type,
			PlayerID:     wsc.playerID,
			LockValue:    msg.LockValue,
			AddStraight:  msg.AddStraight,
			KickTargetID: msg.KickTargetID,
		}

		g.Lock()
		h.rngMu.Lock()
		err = g.Apply(action, h.rng)
		h.rngMu.Unlock()
		g.Unlock()

		if err != nil {
			h.sendError(wsc, err.Error())
			continue
		}

		// Close kicked player's connection
		if msg.Type == game.ActionKickPlayer && msg.KickTargetID != "" {
			h.closePlayerConns(wsc.gameCode, msg.KickTargetID)
		}

		h.broadcastGameState(wsc.gameCode, g)
		h.removeGameIfDone(wsc.gameCode, g)
	}
}

func (h *Hub) broadcastGameState(code string, g *game.Game) {
	g.Lock()
	msg := protocol.ServerMessage{
		Type: "game_state",
		Game: g,
	}
	data, _ := json.Marshal(msg)
	g.Unlock()

	h.mu.RLock()
	conns := h.conns[code]
	h.mu.RUnlock()

	for wsc := range conns {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = wsc.conn.Write(ctx, websocket.MessageText, data)
		cancel()
	}
}

func (h *Hub) sendGameState(wsc *wsConn, g *game.Game) {
	g.Lock()
	msg := protocol.ServerMessage{
		Type: "game_state",
		Game: g,
	}
	data, _ := json.Marshal(msg)
	g.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = wsc.conn.Write(ctx, websocket.MessageText, data)
}

// closePlayerConns closes all WebSocket connections for a given player in a game.
func (h *Hub) closePlayerConns(code, playerID string) {
	h.mu.RLock()
	conns := h.conns[code]
	h.mu.RUnlock()

	for wsc := range conns {
		if wsc.playerID == playerID {
			wsc.cancel()
			wsc.conn.Close(websocket.StatusNormalClosure, "kicked")
		}
	}
}

// removeGameIfDone removes the game from the manager and hub if the game is
// finished or all players have disconnected.
func (h *Hub) removeGameIfDone(code string, g *game.Game) {
	g.Lock()
	done := g.Phase == game.PhaseFinished
	if !done {
		done = true
		for i := range g.Players {
			if g.Players[i].Connected {
				done = false
				break
			}
		}
	}
	g.Unlock()

	if !done {
		return
	}

	h.manager.RemoveGame(code)

	h.mu.Lock()
	delete(h.conns, code)
	h.mu.Unlock()
}

func (h *Hub) sendError(wsc *wsConn, errMsg string) {
	msg := protocol.ServerMessage{
		Type:  "error",
		Error: errMsg,
	}
	data, _ := json.Marshal(msg)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = wsc.conn.Write(ctx, websocket.MessageText, data)
}
