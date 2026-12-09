package route

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"nextjs-go-wsl/internal/articlestore"
)

type validationErrors map[string][]string

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func validateInput(input articlestore.Input) (validationErrors, *time.Time) {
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

	pubAt, err := articlestore.ParsePublishedAtForCreate(input.PublishedAt)
	if err != nil {
		if errors.Is(err, articlestore.ErrInvalidPublished) {
			errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
		} else {
			errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
		}
	}

	return errs, pubAt
}

func GET(w http.ResponseWriter, r *http.Request) {
	store, err := articlestore.Default()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	onlyPublished := r.URL.Query().Get("all") != "1"
	list, err := store.List(time.Now().UTC(), onlyPublished)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list articles"})
		return
	}

	writeJSON(w, http.StatusOK, list)
}

func POST(w http.ResponseWriter, r *http.Request) {
	var input articlestore.Input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	errs, pubAt := validateInput(input)
	if len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	created, err := store.Create(
		strings.TrimSpace(input.Title),
		strings.TrimSpace(input.Body),
		pubAt,
		time.Now().UTC(),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create article"})
		return
	}

	writeJSON(w, http.StatusCreated, created)
}
