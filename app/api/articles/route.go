package route

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

type articleInput struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type validationErrors map[string][]string

var (
	articlesMu sync.Mutex
	nextID     = 3
	articles   = []Article{
		{ID: "1", Title: "First Article", Body: "Hello from Go route handler"},
		{ID: "2", Title: "Second Article", Body: "Routing module practice"},
	}
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// validateArticle checks the input and returns messages per field.
// Length is counted in characters (runes), not bytes.
func validateArticle(input articleInput) validationErrors {
	errs := validationErrors{}

	title := strings.TrimSpace(input.Title)
	if title == "" {
		errs["title"] = append(errs["title"], "タイトルは必須です")
	} else if utf8.RuneCountInString(title) > 100 {
		errs["title"] = append(errs["title"], "タイトルは100文字以内で入力してください")
	}

	if strings.TrimSpace(input.Body) == "" {
		errs["body"] = append(errs["body"], "本文は必須です")
	}

	return errs
}

func GET(w http.ResponseWriter, r *http.Request) {
	articlesMu.Lock()
	snapshot := make([]Article, len(articles))
	copy(snapshot, articles)
	articlesMu.Unlock()

	writeJSON(w, http.StatusOK, snapshot)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input articleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	if errs := validateArticle(input); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	articlesMu.Lock()
	id := strconv.Itoa(nextID)
	nextID++
	created := Article{
		ID:    id,
		Title: strings.TrimSpace(input.Title),
		Body:  strings.TrimSpace(input.Body),
	}
	articles = append(articles, created)
	articlesMu.Unlock()

	writeJSON(w, http.StatusCreated, created)
}
