package repo

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/maliboot/maligo-skeleton/user/domain"
)

func setupUsersTable(t *testing.T) context.Context {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	ctx := conn.Context(context.Background())
	_, err = db.Exec(ctx, `CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		account TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		nickname TEXT NOT NULL DEFAULT '',
		status INTEGER NOT NULL DEFAULT 1,
		last_login_at DATETIME NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME NULL
	)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	return ctx
}

func TestUserRepoCreateAndFind(t *testing.T) {
	ctx := setupUsersTable(t)
	r := NewUser()

	u, err := domain.NewUser("Alice@Example.com", "hash", "Alice")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Create(ctx, u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID == 0 {
		t.Fatal("Create 后应回填自增主键")
	}

	got, err := r.FindByID(ctx, u.ID)
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if got.Account != "alice@example.com" || got.Nickname != "Alice" {
		t.Fatalf("FindByID = %+v", got)
	}

	byAccount, err := r.FindByAccount(ctx, "ALICE@example.com")
	if err != nil {
		t.Fatalf("FindByAccount: %v", err)
	}
	if byAccount.ID != u.ID || !byAccount.Active {
		t.Fatalf("FindByAccount = %+v", byAccount)
	}
}

func TestUserRepoExistsAndNotFound(t *testing.T) {
	ctx := setupUsersTable(t)
	r := NewUser()

	exists, err := r.ExistsByAccount(ctx, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("未注册账号不应存在")
	}

	u, _ := domain.NewUser("alice", "hash", "")
	if err := r.Create(ctx, u); err != nil {
		t.Fatal(err)
	}

	exists, err = r.ExistsByAccount(ctx, "ALICE")
	if err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Fatal("已注册账号应存在")
	}

	if _, err := r.FindByID(ctx, 9999); err == nil {
		t.Fatal("不存在的用户应报错")
	} else if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("应返回 NotFoundError, got %v", err)
	}
}
