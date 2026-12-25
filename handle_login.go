package main

import (
	"net/http"
	"encoding/json"
	"github.com/danl1k3/HTTP-Server/internal/auth"
	"log"
	"time"
)

func (cfg *apiConfig) handleLogin(w http.ResponseWriter, r *http.Request) {
	
	// Decode JSON
	params := UserParams{} 
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		log.Printf("Error decoding user: %s", err)
		respondWithError(w, 500, "Cannot decode user data")
		return
	}
	duration := time.Hour

	if params.ExpiresInSeconds != nil && *params.ExpiresInSeconds < 3600 {
		duration = time.Duration(*params.ExpiresInSeconds) * time.Second
	}

	// Call DB
	userDB, err := cfg.db.GetUser(r.Context(), params.Email)
	if err != nil {
		log.Printf("Error getting user by email: %s", err)
		respondWithError(w, 500, "Something went wrong with DB")
		return
	}

	// Check password
	match, err := auth.CheckPasswordHash(params.Password, userDB.HashedPassword)
	if err != nil {
		log.Printf("Error checking hash: %s", err)
		respondWithError(w, 500, "Error to verify password")
		return
	}
	
	// Make JWT Token
	token, err := auth.MakeJWT(userDB.ID, cfg.JWTSecret, duration)
	if err != nil {
		log.Printf("Error making JWT: %s", err)
		respondWithError(w, 500, "Error making JWT")
		return
	}

	// Map object and return
	user := User{
		ID:        userDB.ID,
		CreatedAt: userDB.CreatedAt,
		UpdatedAt: userDB.UpdatedAt,
		Email:     userDB.Email,
		Token:	   token,
	}
	if match {
		respondWithJSON(w, 200, user)
	} else {
		respondWithError(w, 401, "Unauthorized")
	}
}
