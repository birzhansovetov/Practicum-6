package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"bookstore/models"
)

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var author models.Author
	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(author.Name) == "" {
		http.Error(w, `{"error":"name is required"}`, http.StatusBadRequest)
		return
	}

	author.ID = NextAuthorID
	NextAuthorID++
	Authors = append(Authors, author)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
