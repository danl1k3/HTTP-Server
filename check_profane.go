package main

import (
	"strings"
)

type Respond struct {
	Cleaned_body string `json:"cleaned_body"`
}

func checkProfane(body string) Respond {
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	words := strings.Split(body, " ")
	for i, word := range words {
		if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}

	return Respond{
		Cleaned_body: strings.Join(words, " "),
	}
}
