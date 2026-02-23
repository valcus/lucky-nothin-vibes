package lobby

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"strings"
	"sync"

	"lucky-vibes/server/internal/game"
)

type Manager struct {
	mu    sync.RWMutex
	games map[string]*game.Game
}

func NewManager() *Manager {
	return &Manager{
		games: make(map[string]*game.Game),
	}
}

func (m *Manager) CreateGame(playerName string) (*game.Game, string) {
	code := m.generateCode()

	g := game.NewGame(code)
	playerID := generateID()
	g.Players = append(g.Players, game.Player{
		ID:        playerID,
		Name:      playerName,
		IsCreator: true,
		Connected: false,
	})
	g.Version = 1

	m.mu.Lock()
	m.games[code] = g
	m.mu.Unlock()

	return g, playerID
}

func (m *Manager) JoinGame(code, playerName string) (*game.Game, string, error) {
	m.mu.RLock()
	g, ok := m.games[strings.ToUpper(code)]
	m.mu.RUnlock()

	if !ok {
		return nil, "", fmt.Errorf("game not found")
	}

	g.Lock()
	defer g.Unlock()

	if g.Phase != game.PhaseLobby {
		return nil, "", fmt.Errorf("game already started")
	}
	if len(g.Players) >= game.MaxPlayers {
		return nil, "", fmt.Errorf("game is full")
	}

	playerID := generateID()
	g.Players = append(g.Players, game.Player{
		ID:        playerID,
		Name:      playerName,
		Connected: false,
	})
	g.Version++

	return g, playerID, nil
}

func (m *Manager) RemoveGame(code string) {
	m.mu.Lock()
	delete(m.games, code)
	m.mu.Unlock()
}

func (m *Manager) GetGame(code string) *game.Game {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.games[strings.ToUpper(code)]
}

func (m *Manager) generateCode() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	for {
		code := make([]byte, 4)
		for i := range code {
			n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
			code[i] = letters[n.Int64()]
		}
		c := string(code)
		m.mu.RLock()
		_, exists := m.games[c]
		m.mu.RUnlock()
		if !exists {
			return c
		}
	}
}

func generateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)
}
