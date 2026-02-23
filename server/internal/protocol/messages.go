package protocol

import "lucky-vibes/server/internal/game"

// ClientMessage is sent from client to server over WebSocket.
type ClientMessage struct {
	Type         game.ActionType `json:"type"`
	LockValue    int             `json:"lockValue,omitempty"`
	AddStraight  *bool           `json:"addStraight,omitempty"`
	KickTargetID string          `json:"kickTargetId,omitempty"`
}

// ServerMessage is sent from server to client over WebSocket.
type ServerMessage struct {
	Type string      `json:"type"`
	Game *game.Game  `json:"game,omitempty"`
	Error string     `json:"error,omitempty"`
}

// CreateGameRequest for POST /api/games
type CreateGameRequest struct {
	PlayerName string `json:"playerName"`
}

// CreateGameResponse for POST /api/games
type CreateGameResponse struct {
	Code     string     `json:"code"`
	PlayerID string     `json:"playerId"`
	Game     *game.Game `json:"game"`
}

// JoinGameRequest for POST /api/games/{code}/join
type JoinGameRequest struct {
	PlayerName string `json:"playerName"`
}

// JoinGameResponse for POST /api/games/{code}/join
type JoinGameResponse struct {
	PlayerID string     `json:"playerId"`
	Game     *game.Game `json:"game"`
}
