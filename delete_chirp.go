package main

import (
	"log"
	"net/http"
	"github.com/danl1k3/HTTP-Server/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) DeleteChirp(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Cannot get bearer token: %s", err)
		respondWithError(w, 401, "Bad header, specify auth token")
		return
	}
	
	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		log.Printf("Error validating JWT: %s", err)
		respondWithError(w, 401, "Unauthorized")
		return
	}

	// Check if user is a author of chirp
	targetID := r.PathValue("chirpID")
	convertedID, err := uuid.Parse(targetID)
	if err != nil {
		log.Printf("Error parsing uuid for chirp: %s", err)
		respondWithError(w, 400, "Failed to convert UUID")
		return
	}
	chirp_db, err := cfg.db.GetChirpByID(r.Context(), convertedID)
	if err != nil {
		log.Printf("Error trying get chirp by id: %s", err)
		respondWithError(w, 404, "Not Found")
		return
	}
	if chirp_db.UserID != userID {
		respondWithError(w, 403, "Forbidden")
		return
	}

	_, err = cfg.db.DeleteChirpByID(r.Context(), chirp_db.ID)
	if err != nil {
		log.Printf("Cannot delete chirp: %s", err)
		respondWithError(w, 500, "Somethin went wrong. Cannot delete chirp")
		return
	}
	w.WriteHeader(204)

}
