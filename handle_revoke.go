package main

import (
	"net/http"
	"log"
	"github.com/danl1k3/HTTP-Server/internal/auth"
)

func (cfg *apiConfig) handleRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting bearer token: %s", err)
		respondWithError(w, 400, "You must specify refresh token in Header")
		return
	}
	_, err = cfg.db.RevokeToken(r.Context(), refreshToken)
	if err != nil {
		log.Printf("Error revoking token: %s", err)
		respondWithError(w, 500, "Something went wrong when revoking")
		return	
	}
	w.WriteHeader(204)
}
