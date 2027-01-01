package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"log"
	"net/http"
	"time"
	"github.com/danl1k3/HTTP-Server/internal/auth"
	"github.com/danl1k3/HTTP-Server/internal/database"
)

type User struct {
	ID        	uuid.UUID `json:"id"`
	CreatedAt 	time.Time `json:"created_at"`
	UpdatedAt 	time.Time `json:"updated_at"`
	Email     	string    `json:"email"`
	Token 	  	string    `json:"token,omitempty"`
	RefreshToken 	string	  `json:"refresh_token,omitempty"`
}

type UserParams struct {
	Email 	 	 string `json:"email"`
	Password 	 string `json:"password"`	
}


func (cfg *apiConfig) handleUsers(w http.ResponseWriter, r *http.Request) {
	//Decode
	param := UserParams{}
	err := json.NewDecoder(r.Body).Decode(&param)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Cannot decode JSON")
		return
	}
	
	// Hash the password
	hash, err := auth.HashPassword(param.Password)
	if err != nil {
		log.Printf("Error hashing pswd: %s", err)
		respondWithError(w, 500, "Cannot hash password")
		return
	}

	// Call query
	dbParam := database.CreateUserParams{
				Email: param.Email,
				HashedPassword: hash,
	}
	dbUser, err := cfg.db.CreateUser(r.Context(), dbParam)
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

func (cfg *apiConfig) handleUsersUpdate(w http.ResponseWriter, r *http.Request) {
	// Get Auth Token
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error try to query DB: %s", err)
		respondWithError(w, 401, "Cannot get auth token. Specify it in header")
		return
	}

	// Identify the user
	userID, err := auth.ValidateJWT(token, cfg.JWTSecret)
	if err != nil {
		log.Printf("Error geting validationg JWT: %s", err)
		respondWithError(w, 401, "Failed to validate JWT")
		return
	}

	//Decode
	param := UserParams{}
	err = json.NewDecoder(r.Body).Decode(&param)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Cannot decode JSON")
		return
	}
	
	// Hash the password
	hash, err := auth.HashPassword(param.Password)
	if err != nil {
		log.Printf("Error hashing pswd: %s", err)
		respondWithError(w, 500, "Cannot hash password")
		return
	}
	
	// Update user data
	paramDB := database.UpdateUserParams{
					Email: param.Email,
					HashedPassword: hash,
					ID: userID,
				}
	dbUser, err := cfg.db.UpdateUser(r.Context(), paramDB)
	if err != nil {
		log.Printf("Error updating the user data: %s", err)
		respondWithError(w, 500, "Something went wrong. Cannot update")
		return	
	}

	// Map object, never return the password
	user := User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Email:     dbUser.Email,
	}
	respondWithJSON(w, 200, user)
}
