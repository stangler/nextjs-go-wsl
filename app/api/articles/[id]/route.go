package route

import (
	"encoding/json"
	"net/http"
	"sync"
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

var (
	itemMu       sync.Mutex
	itemArticles = []Article{
		{ID: "1", Title: "First Article", Body: "Hello from Go route handler"},
		{ID: "2", Title: "Second Article", Body: "Routing module practice"},
	}
)

func writeItemJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func findArticleIndexLocked(id string) int {
	for i, a := range itemArticles {
		if a.ID == id {
			return i
		}
	}
	return -1
}

func GET(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	article := itemArticles[idx]
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, article)
}

func PUT(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var input articleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeItemJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	itemArticles[idx].Title = input.Title
	itemArticles[idx].Body = input.Body
	updated := itemArticles[idx]
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, updated)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	itemMu.Lock()
	idx := findArticleIndexLocked(id)
	if idx == -1 {
		itemMu.Unlock()
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}
	itemArticles = append(itemArticles[:idx], itemArticles[idx+1:]...)
	itemMu.Unlock()

	writeItemJSON(w, http.StatusOK, map[string]string{"deleted": id})
}
