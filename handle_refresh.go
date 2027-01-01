package main

import (
	"github.com/danl1k3/HTTP-Server/internal/auth"
	"net/http"
	"time"
	"log"
)

func (cfg *apiConfig) handleRefresh(w http.ResponseWriter, r *http.Request) {
	// Get RefreshToken
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting bearer: %s", err)
		respondWithError(w, 400, "You must specify refresh token in Header")
		return	
	}
	// Query DB for user
	userID, err := cfg.db.GetUserByToken(r.Context(), refreshToken)
	if err != nil {
		log.Printf("Error getting token from db: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}
	newJWT, err := auth.MakeJWT(userID, cfg.JWTSecret, time.Hour) 
	if err != nil {
		log.Printf("Error creating JWT: %s", err)
		respondWithError(w, 500, "Fail to make new JWT")
		return
	}
	type token struct {
		Token string `json:"token"`
	}
	respondWithJSON(w, 200, token{Token: newJWT}) 
}
