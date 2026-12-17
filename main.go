package main

import (
	"net/http"
	"log"
	"sync/atomic"
	"database/sql"
	"os"
	"github.com/danl1k3/HTTP-Server/internal/database"
	"github.com/joho/godotenv"
)

import _ "github.com/lib/pq"

type apiConfig struct {
	fileserverHits atomic.Int32
	database *database.Queries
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

	cfg.database = dbQueries

	// Main app endpoint
	mux.Handle("/app/", cfg.middlewareMetricsInc(appHandler))
	
	// API endpoints
	mux.HandleFunc("GET /api/healthz", handlerHealthz)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)

	// Internal use endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)
	mux.HandleFunc("POST /admin/reset", cfg.handlerReset)
	
	srv := &http.Server{
		Addr: 	 ":" + port,
		Handler: middlewareLog(mux),
	}	
	
	log.Printf("Serving files from %s on port %s", filePathRoot, port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}	
}
