package main

import (
	"net/http"
	"log"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	const filePathRoot = "."
	const port = "8080"
	appHandler := http.StripPrefix("/app", http.FileServer(http.Dir(filePathRoot)))	
	cfg := apiConfig{}
	mux := http.NewServeMux()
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
