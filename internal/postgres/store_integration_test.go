package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
	"github.com/yueli-official/paste/internal/paste"
)

// Each case owns exactly one schema. Never reset public or truncate other schemas.
func isolatedPostgres(t *testing.T, key string) *sql.DB {
	t.Helper()
	dsn := os.Getenv(key)
	if dsn == "" {
		t.Skip(key + " is not set")
	}
	u, err := url.Parse(dsn)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatalf("%s must be a PostgreSQL URL", key)
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	schema := "paste_test_" + strings.ToLower(rand.Text())
	if _, err := admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestStoreLifecycleIntegration(t *testing.T) {
	ctx := context.Background()
	database := isolatedPostgres(t, "PASTE_TEST_DATABASE_URL")
	if err := ApplySchema(ctx, database); err != nil {
		t.Fatal(err)
	}
	store, err := New(database)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)
	value := paste.Paste{
		ID: "019c5d62-4c00-7000-8000-000000000001", Code: "Ab3Def7K", OwnerUserKey: "usr_OWNER",
		Title: "Integration", Tags: []string{"go"}, Visibility: paste.VisibilityUnlisted,
		PasswordHash: []byte("hash"), State: paste.StateActive, Revision: 1, CreatedAt: now, UpdatedAt: now,
		Files: []paste.File{{Path: "main.go", Language: "go", Content: "package main", Order: 0}},
	}
	if _, err := store.Insert(ctx, value); err != nil {
		t.Fatal(err)
	}
	duplicate := value
	duplicate.ID = "019c5d62-4c00-7000-8000-000000000002"
	if _, err := store.Insert(ctx, duplicate); !errors.Is(err, paste.ErrCodeCollision) {
		t.Fatalf("expected code collision, got %v", err)
	}
	stored, err := store.GetByCode(ctx, value.Code)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Files[0].Content != "package main" || !stored.PasswordGuard {
		t.Fatalf("unexpected stored Paste: %#v", stored)
	}
	stored.Title = "Updated"
	stored.Revision = 2
	stored.UpdatedAt = now.Add(time.Minute)
	if _, err := store.Update(ctx, stored, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update(ctx, stored, 1); !errors.Is(err, paste.ErrConflict) {
		t.Fatalf("expected revision conflict, got %v", err)
	}
	stored.Tags = nil
	stored.Revision = 3
	stored.UpdatedAt = now.Add(2 * time.Minute)
	if _, err := store.Update(ctx, stored, 2); err != nil {
		t.Fatalf("nil collection must persist as an empty array: %v", err)
	}
	owned, err := store.ListByOwner(ctx, "usr_OWNER")
	if err != nil {
		t.Fatal(err)
	}
	if len(owned) != 1 || owned[0].Title != "Updated" || owned[0].Tags == nil {
		t.Fatalf("unexpected owner list: %#v", owned)
	}
}
