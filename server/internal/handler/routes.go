package handler

import (
	"net/http"

	"lucky-vibes/server/internal/lobby"
)

func SetupRoutes(manager *lobby.Manager) http.Handler {
	hub := NewHub(manager)
	lh := NewLobbyHandler(manager, hub)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/games", lh.CreateGame)
	mux.HandleFunc("POST /api/games/{code}/join", lh.JoinGame)
	mux.HandleFunc("GET /api/games/{code}/ws", hub.HandleWS)

	return mux
}
