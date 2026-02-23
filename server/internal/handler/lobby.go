package handler

import (
	"encoding/json"
	"net/http"

	"lucky-vibes/server/internal/lobby"
	"lucky-vibes/server/internal/protocol"
)

type LobbyHandler struct {
	manager *lobby.Manager
	hub     *Hub
}

func NewLobbyHandler(manager *lobby.Manager, hub *Hub) *LobbyHandler {
	return &LobbyHandler{manager: manager, hub: hub}
}

func (h *LobbyHandler) CreateGame(w http.ResponseWriter, r *http.Request) {
	var req protocol.CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.PlayerName == "" {
		http.Error(w, "playerName is required", http.StatusBadRequest)
		return
	}

	g, playerID := h.manager.CreateGame(req.PlayerName)

	resp := protocol.CreateGameResponse{
		Code:     g.Code,
		PlayerID: playerID,
		Game:     g,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *LobbyHandler) JoinGame(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	var req protocol.JoinGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.PlayerName == "" {
		http.Error(w, "playerName is required", http.StatusBadRequest)
		return
	}

	g, playerID, err := h.manager.JoinGame(code, req.PlayerName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Broadcast updated player list to existing WS connections
	h.hub.broadcastGameState(g.Code, g)

	resp := protocol.JoinGameResponse{
		PlayerID: playerID,
		Game:     g,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
