package migrations_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/72-mikan/72mican_blog/backend/internal/testutil"
)

var phase1Tables = []string{
	"admin_users", "admin_sessions", "login_attempts", "posts", "tags", "post_tags",
	"media", "contacts", "contact_blocks",
}

func tableCount(t *testing.T, ctx context.Context, url string) int {
	t.Helper()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var n int
	if err := conn.QueryRow(ctx,
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'app' AND table_name = ANY($1)`,
		phase1Tables).Scan(&n); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	return n
}

func TestMigrations_UpDownUp(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewEmptyDB(t)

	if err := testutil.MigrateUp(db.OwnerURL); err != nil {
		t.Fatalf("up: %v", err)
	}
	if n := tableCount(t, ctx, db.OwnerURL); n != len(phase1Tables) {
		t.Fatalf("after up: %d tables, want %d", n, len(phase1Tables))
	}

	if err := testutil.MigrateDown(db.OwnerURL); err != nil {
		t.Fatalf("down: %v", err)
	}
	if n := tableCount(t, ctx, db.OwnerURL); n != 0 {
		t.Fatalf("after down: %d tables, want 0", n)
	}

	if err := testutil.MigrateUp(db.OwnerURL); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if n := tableCount(t, ctx, db.OwnerURL); n != len(phase1Tables) {
		t.Fatalf("after up again: %d tables, want %d", n, len(phase1Tables))
	}
}

// アプリのロール（blog_api）は DML だけができ、DDL はできない（設計/05 §8）。
func TestAppRole_DMLOnly(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewDB(t)

	if _, err := db.App.Exec(ctx, `INSERT INTO app.tags (name, slug) VALUES ('Go', 'go')`); err != nil {
		t.Fatalf("insert as app role: %v", err)
	}
	var n int
	if err := db.App.QueryRow(ctx, `SELECT count(*) FROM app.tags`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("select as app role: n=%d err=%v", n, err)
	}

	for _, ddl := range []string{
		`CREATE TABLE app.evil (id int)`,
		`DROP TABLE app.tags`,
		`ALTER TABLE app.posts ADD COLUMN evil int`,
		`CREATE TABLE public.evil (id int)`,
	} {
		if _, err := db.App.Exec(ctx, ddl); err == nil {
			t.Errorf("app role must not run DDL: %s", ddl)
		}
	}
}

// 制約が効いていること（スラッグの形式・公開日時の必須・updated_at の自動更新）。
func TestConstraints(t *testing.T) {
	ctx := context.Background()
	db := testutil.NewDB(t)

	var adminID string
	if err := db.App.QueryRow(ctx, `INSERT INTO app.admin_users (email, password_hash, display_name, totp_secret)
		VALUES ('admin@example.com', 'x', 'admin', 'x') RETURNING id`).Scan(&adminID); err != nil {
		t.Fatalf("insert admin: %v", err)
	}

	bad := []struct{ name, sql string }{
		{"大文字のメール", `INSERT INTO app.admin_users (email, password_hash, display_name, totp_secret) VALUES ('A@example.com','x','a','x')`},
		{"スラッグに大文字", `INSERT INTO app.posts (author_id, slug, title) VALUES ('` + adminID + `', 'Bad-Slug', 't')`},
		{"公開なのに公開日時なし", `INSERT INTO app.posts (author_id, slug, title, status) VALUES ('` + adminID + `', 'ok', 't', 'published')`},
		{"不正なステータス", `INSERT INTO app.posts (author_id, slug, title, status) VALUES ('` + adminID + `', 'ok2', 't', 'deleted')`},
	}
	for _, b := range bad {
		if _, err := db.App.Exec(ctx, b.sql); err == nil {
			t.Errorf("%s: expected constraint violation", b.name)
		}
	}

	var before, after string
	if err := db.App.QueryRow(ctx, `INSERT INTO app.tags (name, slug, updated_at) VALUES ('Go','go', now() - interval '1 day')
		RETURNING updated_at::text`).Scan(&before); err != nil {
		t.Fatalf("insert tag: %v", err)
	}
	if err := db.App.QueryRow(ctx, `UPDATE app.tags SET name = 'Golang' WHERE slug = 'go' RETURNING updated_at::text`).Scan(&after); err != nil {
		t.Fatalf("update tag: %v", err)
	}
	if before == after {
		t.Error("updated_at was not refreshed by the trigger")
	}
}
