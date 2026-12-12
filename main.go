package main

import (
	"net/http"
	"log"
	"io"
	"sync/atomic"
	"fmt"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request){
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) getHits(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, fmt.Sprintf(`
<html>
  <body>
	<h1>Welcome, Chirpy Admin</h1>
    	<p>Chirpy has been visited %d times!</p>
  </body>
</html>
`, cfg.fileserverHits.Load()))	
}

func (cfg *apiConfig) resetHits(w http.ResponseWriter, req *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}

func getHealthz(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "OK\n")	
}

func middlewareLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func (w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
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
	mux.HandleFunc("GET /api/healthz", getHealthz)
	mux.HandleFunc("POST /api/validate_chirp", handlerValidateChirp)

	// Internal use endpoints
	mux.HandleFunc("GET /admin/metrics", cfg.getHits)
	mux.HandleFunc("POST /admin/reset", cfg.resetHits)
	
	srv := &http.Server{
		Addr: 	 ":" + port,
		Handler: middlewareLog(mux),
	}	
	
	log.Printf("Serving files from %s on port %s", filePathRoot, port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}	
}
