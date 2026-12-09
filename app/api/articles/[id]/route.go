package route

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"nextjs-go-wsl/internal/articlestore"
)

type validationErrors map[string][]string

func writeItemJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseArticleID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func validateUpdateInput(input articlestore.Input) (validationErrors, bool, *time.Time) {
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

	pubAt, hasPub, err := articlestore.ParsePublishedAtForUpdate(input.PublishedAt)
	if err != nil {
		errs["published_at"] = append(errs["published_at"], "公開日時の形式が正しくありません")
	}

	return errs, hasPub, pubAt
}

func GET(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	onlyPublished := r.URL.Query().Get("all") != "1"
	article, err := store.Find(id, time.Now().UTC(), onlyPublished)
	if err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to get article"})
		return
	}

	writeItemJSON(w, http.StatusOK, article)
}

func PUT(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	var input articlestore.Input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeItemJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	errs, hasPub, pubAt := validateUpdateInput(input)
	if len(errs) > 0 {
		writeItemJSON(w, http.StatusUnprocessableEntity, map[string]any{"errors": errs})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	updated, err := store.Update(
		id,
		strings.TrimSpace(input.Title),
		strings.TrimSpace(input.Body),
		hasPub,
		pubAt,
		time.Now().UTC(),
	)
	if err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to update article"})
		return
	}

	writeItemJSON(w, http.StatusOK, updated)
}

func DELETE(w http.ResponseWriter, r *http.Request) {
	id, ok := parseArticleID(r.PathValue("id"))
	if !ok {
		writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
		return
	}

	store, err := articlestore.Default()
	if err != nil {
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to open database"})
		return
	}

	if err := store.Delete(id); err != nil {
		if errors.Is(err, articlestore.ErrNotFound) {
			writeItemJSON(w, http.StatusNotFound, map[string]string{"error": "article not found"})
			return
		}
		writeItemJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to delete article"})
		return
	}

	writeItemJSON(w, http.StatusOK, map[string]string{"deleted": strconv.FormatInt(id, 10)})
}
