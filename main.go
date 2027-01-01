package main

import (
	"database/sql"
	"github.com/danl1k3/HTTP-Server/internal/database"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"sync/atomic"
)

import _ "github.com/lib/pq"

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform	string
	JWTSecret	string
}

func main() {
	godotenv.Load()
	const filePathRoot = "."
	const port = "8080"

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to open conn to DB")
	}
	dbQueries := database.New(db)

	appHandler := http.StripPrefix("/app", http.FileServer(http.Dir(filePathRoot)))
	cfg := apiConfig{}
	mux := http.NewServeMux()
	
	// Configure cfg
	cfg.db = dbQueries
	cfg.platform = os.Getenv("PLATFORM")
	cfg.JWTSecret = os.Getenv("JWT_SECRET")

	// Main app endpoint
	mux.Handle("/app/", cfg.middlewareMetricsInc(appHandler))

	// API endpoints
	mux.HandleFunc("GET /api/healthz", handlerHealthz)
	mux.HandleFunc("POST /api/users", cfg.handleUsers)
	mux.HandleFunc("PUT /api/users", cfg.handleUsersUpdate)
	mux.HandleFunc("POST /api/chirps", cfg.handlerChirps)
	mux.HandleFunc("GET /api/chirps", cfg.getAllChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", cfg.getChirp)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.DeleteChirp)
	mux.HandleFunc("POST /api/login", cfg.handleLogin)
	mux.HandleFunc("POST /api/refresh", cfg.handleRefresh)
	mux.HandleFunc("POST /api/revoke", cfg.handleRevoke)

	// Internal use endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.handlerReset)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: middlewareLog(mux),
	}

	log.Printf("Serving files from %s on port %s", filePathRoot, port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}
}
