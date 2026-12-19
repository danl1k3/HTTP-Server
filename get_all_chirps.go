package main

import (
	"log"
	"net/http"
)

func (cfg *apiConfig) getAllChirps(w http.ResponseWriter, r *http.Request) {
	chirps_db, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		log.Printf("Error retrieving all chirps: %s", err)
		respondWithError(w, 500, "Something went wrong with DB")
		return
	}
	payload := []chirp{}
	chirpTmp := chirp{}
	for _, chirp_db := range chirps_db {
		chirpTmp = chirp{
			ID: chirp_db.ID,
			CreatedAt: chirp_db.CreatedAt,
			UpdatedAt: chirp_db.UpdatedAt,
			Body: chirp_db.Body,
			UserID: chirp_db.UserID,
		}
		payload = append(payload, chirpTmp)
	}
	respondWithJSON(w, 200, payload)
}
