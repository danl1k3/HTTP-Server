package main

import (
	"net/http"
	"log"
	"io"
)


func main() {
	const filePathRoot = "."
	const port = "8080"
	
	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir(filePathRoot))))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, req *http.Request) {
	
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "OK")
	})
	
	srv := &http.Server{
		Addr: 	 ":" + port,
		Handler: mux,
	}	
	
	log.Printf("Serving files from %s on port %s", filePathRoot, port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}	
}
