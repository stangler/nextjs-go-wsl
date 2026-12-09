package articlestore

import (
	"bytes"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open(%q) failed: %v", dbPath, err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	return store
}

func TestCRUDAndTimestamps(t *testing.T) {
	store := newTestStore(t)
	baseNow := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	pubTime := baseNow.Add(-1 * time.Hour)

	created, err := store.Create("初版タイトル", "初版本文", &pubTime, baseNow)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero ID, got %d", created.ID)
	}
	if created.CreatedAt == 0 || created.UpdatedAt == 0 {
		t.Fatalf("expected non-zero created_at and updated_at, got created=%d updated=%d", created.CreatedAt, created.UpdatedAt)
	}
	if created.PublishedAt == nil || !created.PublishedAt.Equal(pubTime) {
		t.Fatalf("expected PublishedAt=%v, got %v", pubTime, created.PublishedAt)
	}

	found, err := store.Find(created.ID, baseNow, false)
	if err != nil {
		t.Fatalf("Find failed: %v", err)
	}
	if found.Title != "初版タイトル" || found.Body != "初版本文" {
		t.Fatalf("unexpected found article: %+v", found)
	}

	laterNow := baseNow.Add(10 * time.Minute)
	updated, err := store.Update(created.ID, "更新後タイトル", "更新後本文", false, nil, laterNow)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}
	if updated.Title != "更新後タイトル" || updated.Body != "更新後本文" {
		t.Fatalf("unexpected updated article: %+v", updated)
	}
	if updated.UpdatedAt <= created.UpdatedAt {
		t.Fatalf("expected updated_at to advance: created.UpdatedAt=%d, updated.UpdatedAt=%d", created.UpdatedAt, updated.UpdatedAt)
	}
	if updated.PublishedAt == nil || !updated.PublishedAt.Equal(pubTime) {
		t.Fatalf("expected PublishedAt preserved (%v), got %v", pubTime, updated.PublishedAt)
	}

	if err := store.Delete(created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err = store.Find(created.ID, baseNow, false)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestPublishedScopeAndOrdering(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	pastOlder := now.Add(-2 * time.Hour)
	pastNewer := now.Add(-1 * time.Hour)
	exactNow := now
	oneSecLater := now.Add(1 * time.Second)
	future := now.Add(2 * time.Hour)

	aPastOlder, err := store.Create("過去（古い）", "body", &pastOlder, now)
	if err != nil {
		t.Fatalf("create pastOlder: %v", err)
	}
	aPastNewer, err := store.Create("過去（新しい）", "body", &pastNewer, now)
	if err != nil {
		t.Fatalf("create pastNewer: %v", err)
	}
	aExactNow, err := store.Create("現在ちょうど", "body", &exactNow, now)
	if err != nil {
		t.Fatalf("create exactNow: %v", err)
	}
	_, err = store.Create("1秒後", "body", &oneSecLater, now)
	if err != nil {
		t.Fatalf("create oneSecLater: %v", err)
	}
	_, err = store.Create("未来", "body", &future, now)
	if err != nil {
		t.Fatalf("create future: %v", err)
	}
	_, err = store.Create("未公開", "body", nil, now)
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}

	published, err := store.List(now, true)
	if err != nil {
		t.Fatalf("List(onlyPublished=true) failed: %v", err)
	}

	// Expected order: exactNow (12:00:00), pastNewer (11:00:00), pastOlder (10:00:00).
	// 1s later, future, and nil must be excluded.
	if len(published) != 3 {
		t.Fatalf("expected 3 published articles, got %d (%+v)", len(published), published)
	}
	if published[0].ID != aExactNow.ID {
		t.Fatalf("expected first to be exactNow (ID=%d), got ID=%d (%s)", aExactNow.ID, published[0].ID, published[0].Title)
	}
	if published[1].ID != aPastNewer.ID {
		t.Fatalf("expected second to be pastNewer (ID=%d), got ID=%d (%s)", aPastNewer.ID, published[1].ID, published[1].Title)
	}
	if published[2].ID != aPastOlder.ID {
		t.Fatalf("expected third to be pastOlder (ID=%d), got ID=%d (%s)", aPastOlder.ID, published[2].ID, published[2].Title)
	}

	all, err := store.List(now, false)
	if err != nil {
		t.Fatalf("List(onlyPublished=false) failed: %v", err)
	}
	if len(all) != 6 {
		t.Fatalf("expected 6 total articles, got %d", len(all))
	}
}

func TestMassAssignmentAndPublishedAtTransitions(t *testing.T) {
	store := newTestStore(t)
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	rawPayload := []byte(`{
		"id": 9999,
		"created_at": 1,
		"updated_at": 1,
		"title": "マスアサインメント検証",
		"body": "本文テキスト",
		"published_at": "2026-12-10T11:30:00Z"
	}`)

	var input Input
	if err := json.NewDecoder(bytes.NewReader(rawPayload)).Decode(&input); err != nil {
		t.Fatalf("decode input: %v", err)
	}

	pubAt, err := ParsePublishedAtForCreate(input.PublishedAt)
	if err != nil {
		t.Fatalf("ParsePublishedAtForCreate: %v", err)
	}

	created, err := store.Create(input.Title, input.Body, pubAt, now)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 9999 {
		t.Fatalf("expected auto-increment ID instead of 9999")
	}
	if created.CreatedAt == 1 || created.UpdatedAt == 1 {
		t.Fatalf("expected server-set timestamps instead of 1, got created=%d updated=%d", created.CreatedAt, created.UpdatedAt)
	}
	if created.PublishedAt == nil || !created.PublishedAt.Equal(time.Date(2026, 12, 10, 11, 30, 0, 0, time.UTC)) {
		t.Fatalf("unexpected PublishedAt: %v", created.PublishedAt)
	}

	// Update omitting published_at -> keep existing published_at
	rawOmitPub := []byte(`{"title": "タイトルのみ更新", "body": "本文テキスト"}`)
	var inputOmit Input
	if err := json.NewDecoder(bytes.NewReader(rawOmitPub)).Decode(&inputOmit); err != nil {
		t.Fatalf("decode omit input: %v", err)
	}
	pubVal, hasPub, err := ParsePublishedAtForUpdate(inputOmit.PublishedAt)
	if err != nil || hasPub {
		t.Fatalf("expected hasPub=false, nil err; got hasPub=%v err=%v", hasPub, err)
	}
	updatedKeep, err := store.Update(created.ID, inputOmit.Title, inputOmit.Body, hasPub, pubVal, now.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("Update keep: %v", err)
	}
	if updatedKeep.PublishedAt == nil || !updatedKeep.PublishedAt.Equal(*created.PublishedAt) {
		t.Fatalf("expected published_at preserved (%v), got %v", created.PublishedAt, updatedKeep.PublishedAt)
	}

	// Update with explicit null published_at -> unpublish (nil)
	rawNullPub := []byte(`{"title": "非公開化", "body": "本文テキスト", "published_at": null}`)
	var inputNull Input
	if err := json.NewDecoder(bytes.NewReader(rawNullPub)).Decode(&inputNull); err != nil {
		t.Fatalf("decode null input: %v", err)
	}
	pubValNull, hasPubNull, err := ParsePublishedAtForUpdate(inputNull.PublishedAt)
	if err != nil || !hasPubNull || pubValNull != nil {
		t.Fatalf("expected hasPub=true, val=nil; got hasPub=%v val=%v err=%v", hasPubNull, pubValNull, err)
	}
	updatedUnpub, err := store.Update(created.ID, inputNull.Title, inputNull.Body, hasPubNull, pubValNull, now.Add(10*time.Minute))
	if err != nil {
		t.Fatalf("Update unpublish: %v", err)
	}
	if updatedUnpub.PublishedAt != nil {
		t.Fatalf("expected PublishedAt to be nil after null update, got %v", updatedUnpub.PublishedAt)
	}
}
