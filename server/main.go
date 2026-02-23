package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"lucky-vibes/server/internal/handler"
	"lucky-vibes/server/internal/lobby"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	manager := lobby.NewManager()
	routes := handler.SetupRoutes(manager)

	// Serve static files from client build with SPA fallback
	distDir := "../client/dist"

	mux := http.NewServeMux()
	mux.Handle("/api/", routes)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Try to serve the requested file
		path := filepath.Join(distDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			http.FileServer(http.Dir(distDir)).ServeHTTP(w, r)
			return
		}
		// SPA fallback: serve index.html for client-side routing
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
