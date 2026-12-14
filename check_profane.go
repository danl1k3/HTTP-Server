package main

import (
	"strings"
)

type Respond struct {
	Cleaned_body string `json:"cleaned_body"`
}

func checkProfane(body string) Respond {
	badWords := []string{"kerfuffle", "sharbert", "fornax"}
	res := []string{}
	words := strings.Split(body, " ")
	isBad := false
	for _, word := range words {
		isBad = false
		for _, badWord := range badWords {
			if strings.ToLower(word) == badWord {
				res = append(res, "****")
				isBad = true
				break
			}
		}
		if isBad == false {
			res = append(res, word)
		} 

	}
	respond := strings.Join(res, " ")
	return Respond{Cleaned_body: respond}
}
