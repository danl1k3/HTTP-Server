package main

import (
	"net/http"
	"encoding/json"
	"github.com/danl1k3/HTTP-Server/internal/auth"
	"github.com/danl1k3/HTTP-Server/internal/database"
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
	if !match {
		respondWithError(w, 401, "Unauthorized")	
	}

	// Make JWT Token
	JWTDuration := time.Hour
	token, err := auth.MakeJWT(userDB.ID, cfg.JWTSecret, JWTDuration)
	if err != nil {
		log.Printf("Error making JWT: %s", err)
		respondWithError(w, 500, "Error making JWT")
		return
	}

	// Add refreshToken
	refreshToken := auth.MakeRefreshToken()
	expirationTime := time.Now().UTC().Add(time.Hour * 24 * 60)
	refreshParams := database.AddRefreshTokenParams{
						Token: refreshToken,
						UserID: userDB.ID,
						ExpiresAt: expirationTime,
					}
	_, err = cfg.db.AddRefreshToken(r.Context(), refreshParams)
	if err != nil {
		log.Printf("Error adding refreshToken: %s", err)
		respondWithError(w, 500, "Error issuing refresh token")
		return
	}
	// Map object and return
	user := User{
		ID:        userDB.ID,
		CreatedAt: userDB.CreatedAt,
		UpdatedAt: userDB.UpdatedAt,
		Email:     userDB.Email,
		Token:	   token,
		RefreshToken: refreshToken,
	}
	respondWithJSON(w, 200, user)
}
