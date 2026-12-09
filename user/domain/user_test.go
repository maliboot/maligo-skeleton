package domain

import (
	"testing"
	"time"

	maliErr "github.com/maliboot/maligo/error"
)

func TestNewUserNormalizesAccount(t *testing.T) {
	u, err := NewUser("  Alice@Example.COM ", "hash", " Alice ")
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}
	if u.Account != "alice@example.com" {
		t.Fatalf("Account = %q, want alice@example.com", u.Account)
	}
	if u.Nickname != "Alice" {
		t.Fatalf("Nickname = %q, want Alice", u.Nickname)
	}
	if !u.Active {
		t.Fatal("新用户应默认启用")
	}
}

func TestNewUserRejectsBlank(t *testing.T) {
	if _, err := NewUser("   ", "hash", ""); err == nil {
		t.Fatal("空账号应报错")
	}
	if _, err := NewUser("alice", "", ""); err == nil {
		t.Fatal("空密码应报错")
	}
}

func TestCanLogin(t *testing.T) {
	u, err := NewUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := u.CanLogin(); err != nil {
		t.Fatalf("启用账号应可登录: %v", err)
	}

	u.Active = false
	if err := u.CanLogin(); err == nil {
		t.Fatal("停用账号应拒绝登录")
	} else if ae, ok := err.(*maliErr.AppError); !ok || ae.Code != maliErr.CodeUserAuthFailed {
		t.Fatalf("停用错误码应为 CodeUserAuthFailed, got %v", err)
	}
}

func TestMarkLoggedIn(t *testing.T) {
	u, err := NewUser("alice", "hash", "")
	if err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	if err := u.MarkLoggedIn(at); err != nil {
		t.Fatal(err)
	}
	if u.LastLoginAt == nil || !u.LastLoginAt.Equal(at) {
		t.Fatalf("LastLoginAt = %v, want %v", u.LastLoginAt, at)
	}
}
