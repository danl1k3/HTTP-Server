package main

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/danl1k3/HTTP-Server/internal/database"
	"github.com/google/uuid"
	"time"
)


func (cfg *apiConfig)handlerChirps(w http.ResponseWriter, r *http.Request) {

	type parameters struct {
		Body string `json:"body"`
		UserID string `json:"user_id"`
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
	idConverted, err := uuid.Parse(params.UserID)
	if err != nil {
		log.Printf("Error converting userID to uuid: %s", err)
		respondWithError(w, 422, "Invalid user ID")
		return
	}
	//body := checkProfane(params.Body)
	db_params := database.AddChirpParams{
					Body: checkProfane(params.Body),
					UserID: idConverted,
				}
	chirp_db, err := cfg.db.AddChirp(r.Context(), db_params)
	if err != nil {
		log.Printf("Error adding chirp to chirps: %s", err)
		respondWithError(w, 500, "Something went wrong in DB")
		return
	}
	type chirp struct {
		ID uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body string `json:"body"`
		UserID uuid.UUID `json:"user_id"`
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
