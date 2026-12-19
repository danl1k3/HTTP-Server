package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"log"
	"net/http"
	"time"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
}

func (cfg *apiConfig) handleUsers(w http.ResponseWriter, r *http.Request) {
	//Decode
	type parameters struct {
		Email string `json:"email"`
	}
	param := parameters{}
	err := json.NewDecoder(r.Body).Decode(&param)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Cannot decode JSON")
		return
	}

	// Call query
	dbUser, err := cfg.db.CreateUser(r.Context(), param.Email)
	if err != nil {
		log.Printf("Error try to query DB: %s", err)
		respondWithError(w, 500, "Database error")
		return
	}

	// Map object
	user := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}
	// Marshall and send code
	respondWithJSON(w, 201, user)
}
