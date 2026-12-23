package main

import (
	"log"
	"net/http"
	"github.com/google/uuid"
)

func (cfg *apiConfig) getChirp(w http.ResponseWriter, r *http.Request) {

	targetID := r.PathValue("chirpID")
	convertedID, err := uuid.Parse(targetID)
	if err != nil {
		log.Printf("Error parsing uuid for chirp: %s", err)
		respondWithError(w, 500, "Failed to convert UUID")
		return
	}
	chirp_db, err := cfg.db.GetChirpByID(r.Context(), convertedID)
	if err != nil {
		log.Printf("Error trying get chirp by id: %s", err)
		respondWithError(w, 404, "Not Found")
		return
	}
	payload := chirp{
		ID: chirp_db.ID,
		CreatedAt: chirp_db.CreatedAt,
		UpdatedAt: chirp_db.UpdatedAt,
		Body: chirp_db.Body,
		UserID: chirp_db.UserID,
	}
	respondWithJSON(w, 200, payload)
}
