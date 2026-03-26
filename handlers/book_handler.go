package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"bookstore/models"

	"github.com/gorilla/mux"
)

var (
	Books          = []models.Book{}
	NextBookID     = 1
	Authors        = []models.Author{}
	NextAuthorID   = 1
	Categories     = []models.Category{}
	NextCategoryID = 1
)

func GetBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	category := strings.TrimSpace(r.URL.Query().Get("category"))
	author := strings.TrimSpace(r.URL.Query().Get("author"))

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	filtered := []models.Book{}

	for _, book := range Books {
		match := true

		if category != "" {
			categoryID := findCategoryIDByName(category)
			if categoryID == 0 || book.CategoryID != categoryID {
				match = false
			}
		}

		if author != "" {
			authorID := findAuthorIDByName(author)
			if authorID == 0 || book.AuthorID != authorID {
				match = false
			}
		}

		if match {
			filtered = append(filtered, book)
		}
	}

	start := (page - 1) * limit
	if start >= len(filtered) {
		json.NewEncoder(w).Encode([]models.Book{})
		return
	}

	end := start + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	json.NewEncoder(w).Encode(filtered[start:end])
}

func GetBookByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, `{"error":"invalid book id"}`, http.StatusBadRequest)
		return
	}

	for _, book := range Books {
		if book.ID == id {
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, `{"error":"book not found"}`, http.StatusNotFound)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if errMsg := validateBook(book); errMsg != "" {
		http.Error(w, `{"error":"`+errMsg+`"}`, http.StatusBadRequest)
		return
	}

	book.ID = NextBookID
	NextBookID++
	Books = append(Books, book)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, `{"error":"invalid book id"}`, http.StatusBadRequest)
		return
	}

	var updatedBook models.Book
	if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if errMsg := validateBook(updatedBook); errMsg != "" {
		http.Error(w, `{"error":"`+errMsg+`"}`, http.StatusBadRequest)
		return
	}

	for i, book := range Books {
		if book.ID == id {
			updatedBook.ID = id
			Books[i] = updatedBook
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}

	http.Error(w, `{"error":"book not found"}`, http.StatusNotFound)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		http.Error(w, `{"error":"invalid book id"}`, http.StatusBadRequest)
		return
	}

	for i, book := range Books {
		if book.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			json.NewEncoder(w).Encode(map[string]string{"message": "book deleted"})
			return
		}
	}

	http.Error(w, `{"error":"book not found"}`, http.StatusNotFound)
}

func validateBook(book models.Book) string {
	if strings.TrimSpace(book.Title) == "" {
		return "title is required"
	}
	if book.AuthorID <= 0 {
		return "author_id is required"
	}
	if book.CategoryID <= 0 {
		return "category_id is required"
	}
	if book.Price < 0 {
		return "price must be at least 0"
	}
	if !authorExists(book.AuthorID) {
		return "author does not exist"
	}
	if !categoryExists(book.CategoryID) {
		return "category does not exist"
	}
	return ""
}

func authorExists(id int) bool {
	for _, author := range Authors {
		if author.ID == id {
			return true
		}
	}
	return false
}

func categoryExists(id int) bool {
	for _, category := range Categories {
		if category.ID == id {
			return true
		}
	}
	return false
}

func findAuthorIDByName(name string) int {
	for _, author := range Authors {
		if strings.EqualFold(author.Name, name) {
			return author.ID
		}
	}
	return 0
}

func findCategoryIDByName(name string) int {
	for _, category := range Categories {
		if strings.EqualFold(category.Name, name) {
			return category.ID
		}
	}
	return 0
}
