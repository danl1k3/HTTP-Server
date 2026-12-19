package main

import (
	"net/http"
	"log"
)

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform == "dev" {
		cfg.fileserverHits.Store(0)
		count, err := cfg.db.DeleteUsers(r.Context())
		if err != nil {
			log.Printf("Error deleting users: %s", err)
			respondWithError(w, 500, "Database error")
			return
		}
		type resp struct {
			Deleted int64 `json:"deleted"`
		}
		respond := resp{
			Deleted: count,
		}
		respondWithJSON(w, 200, respond)
	} else {
		respondWithError(w, 403, "Forbidden")
	}
}
