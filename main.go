package main

import (
	"net/http"
	"log"
)

func main() {
	mux := http.NewServeMux()
	srv := http.Server{
		Addr: ":8080",
		Handler: mux,
	}


	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("HTTP server ListenAndServe: %v", err)
	}
}
