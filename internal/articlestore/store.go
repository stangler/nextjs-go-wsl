package articlestore

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound         = errors.New("article not found")
	ErrInvalidPublished = errors.New("invalid published_at")
)

type Article struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   int64      `json:"created_at"`
	UpdatedAt   int64      `json:"updated_at"`
}

type Input struct {
	Title       string          `json:"title"`
	Body        string          `json:"body"`
	PublishedAt json.RawMessage `json:"published_at"`
}

type Store struct {
	db *sql.DB
}

var (
	defaultOnce  sync.Once
	defaultStore *Store
	defaultErr   error
)

func Default() (*Store, error) {
	defaultOnce.Do(func() {
		dbPath := os.Getenv("ARTICLES_DB_PATH")
		if strings.TrimSpace(dbPath) == "" {
			dbPath = filepath.Join("data", "app.db")
		}
		defaultStore, defaultErr = Open(dbPath)
	})
	return defaultStore, defaultErr
}

func Open(path string) (*Store, error) {
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create db directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	const schema = `
CREATE TABLE IF NOT EXISTS articles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	body TEXT NOT NULL,
	published_at INTEGER,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);`
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create articles table: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func ParsePublishedAtForCreate(raw json.RawMessage) (*time.Time, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return nil, ErrInvalidPublished
	}
	t, err := parseRFC3339(str)
	if err != nil {
		return nil, ErrInvalidPublished
	}
	return &t, nil
}

// ParsePublishedAtForUpdate returns:
// - changed=false: published_at omitted in JSON -> keep existing value
// - changed=true, val=nil: published_at explicitly null -> unpublish
// - changed=true, val!=nil: published_at set to parsed RFC3339 time
func ParsePublishedAtForUpdate(raw json.RawMessage) (val *time.Time, changed bool, err error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, false, nil
	}
	if trimmed == "null" {
		return nil, true, nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err != nil {
		return nil, false, ErrInvalidPublished
	}
	t, err := parseRFC3339(str)
	if err != nil {
		return nil, false, ErrInvalidPublished
	}
	return &t, true, nil
}

func parseRFC3339(s string) (time.Time, error) {
	if strings.TrimSpace(s) == "" {
		return time.Time{}, ErrInvalidPublished
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func scanArticle(row *sql.Row) (Article, error) {
	var (
		a           Article
		publishedAt sql.NullInt64
	)
	if err := row.Scan(&a.ID, &a.Title, &a.Body, &publishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Article{}, ErrNotFound
		}
		return Article{}, err
	}
	if publishedAt.Valid {
		t := time.Unix(publishedAt.Int64, 0).UTC()
		a.PublishedAt = &t
	}
	return a, nil
}

func scanArticleRow(rows *sql.Rows) (Article, error) {
	var (
		a           Article
		publishedAt sql.NullInt64
	)
	if err := rows.Scan(&a.ID, &a.Title, &a.Body, &publishedAt, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return Article{}, err
	}
	if publishedAt.Valid {
		t := time.Unix(publishedAt.Int64, 0).UTC()
		a.PublishedAt = &t
	}
	return a, nil
}

func (s *Store) List(now time.Time, onlyPublished bool) ([]Article, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if onlyPublished {
		nowUnix := now.UTC().Unix()
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE published_at IS NOT NULL AND published_at <= ?
ORDER BY published_at DESC, id DESC`
		rows, err = s.db.Query(q, nowUnix)
	} else {
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
ORDER BY id DESC`
		rows, err = s.db.Query(q)
	}
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	defer rows.Close()

	list := make([]Article, 0)
	for rows.Next() {
		a, err := scanArticleRow(rows)
		if err != nil {
			return nil, fmt.Errorf("scan article: %w", err)
		}
		list = append(list, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate articles: %w", err)
	}
	return list, nil
}

func (s *Store) Find(id int64, now time.Time, onlyPublished bool) (Article, error) {
	if onlyPublished {
		nowUnix := now.UTC().Unix()
		const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE id = ? AND published_at IS NOT NULL AND published_at <= ?`
		return scanArticle(s.db.QueryRow(q, id, nowUnix))
	}
	const q = `
SELECT id, title, body, published_at, created_at, updated_at
FROM articles
WHERE id = ?`
	return scanArticle(s.db.QueryRow(q, id))
}

func (s *Store) Create(title, body string, publishedAt *time.Time, now time.Time) (Article, error) {
	nowUnix := now.UTC().Unix()
	var pubUnix sql.NullInt64
	if publishedAt != nil {
		pubUnix = sql.NullInt64{Int64: publishedAt.UTC().Unix(), Valid: true}
	}

	const q = `
INSERT INTO articles (title, body, published_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?)`
	res, err := s.db.Exec(q, title, body, pubUnix, nowUnix, nowUnix)
	if err != nil {
		return Article{}, fmt.Errorf("insert article: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Article{}, fmt.Errorf("last insert id: %w", err)
	}

	return s.Find(id, now, false)
}

func (s *Store) Update(id int64, title, body string, hasPublished bool, publishedAt *time.Time, now time.Time) (Article, error) {
	current, err := s.Find(id, now, false)
	if err != nil {
		return Article{}, err
	}

	var pubUnix sql.NullInt64
	if hasPublished {
		if publishedAt != nil {
			pubUnix = sql.NullInt64{Int64: publishedAt.UTC().Unix(), Valid: true}
		}
	} else if current.PublishedAt != nil {
		pubUnix = sql.NullInt64{Int64: current.PublishedAt.UTC().Unix(), Valid: true}
	}

	updatedUnix := now.UTC().Unix()
	if updatedUnix <= current.UpdatedAt {
		updatedUnix = current.UpdatedAt + 1
	}

	const q = `
UPDATE articles
SET title = ?, body = ?, published_at = ?, updated_at = ?
WHERE id = ?`
	if _, err := s.db.Exec(q, title, body, pubUnix, updatedUnix, id); err != nil {
		return Article{}, fmt.Errorf("update article: %w", err)
	}

	return s.Find(id, now, false)
}

func (s *Store) Delete(id int64) error {
	const q = `DELETE FROM articles WHERE id = ?`
	res, err := s.db.Exec(q, id)
	if err != nil {
		return fmt.Errorf("delete article: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
