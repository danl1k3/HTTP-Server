package main

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/danl1k3/HTTP-Server/internal/database"
	"github.com/google/uuid"
	"time"
	"github.com/danl1k3/HTTP-Server/internal/auth"
)

type chirp struct {
		ID uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body string `json:"body"`
		UserID uuid.UUID `json:"user_id"`
	}


func (cfg *apiConfig) handlerChirps(w http.ResponseWriter, r *http.Request) {

	type parameters struct {
		Body string `json:"body"`
	}

	params := parameters{}
	err := json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 500, "Cannot decode JSON")
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	// Auth
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error geting bearer: %s", err)
		respondWithError(w, 500, "Failed to obtain JWT from header, check auth header.")
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		log.Printf("Error geting validationg JWT: %s", err)
		respondWithError(w, 500, "Failed to validate JWT")
		return
	}

	db_params := database.AddChirpParams{
					Body: checkProfane(params.Body),
					UserID: userID,
				}
	chirp_db, err := cfg.db.AddChirp(r.Context(), db_params)
	if err != nil {
		log.Printf("Error adding chirp to chirps: %s", err)
		respondWithError(w, 500, "Something went wrong in DB")
		return
	}
	payload := chirp{
			ID: chirp_db.ID,
			CreatedAt: chirp_db.CreatedAt,
			UpdatedAt: chirp_db.UpdatedAt,
			Body: chirp_db.Body,
			UserID: chirp_db.UserID,
		}
	respondWithJSON(w, 201, payload)
}
