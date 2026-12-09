package app

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	maliErr "github.com/maliboot/maligo/error"

	"github.com/maliboot/maligo-skeleton/user/client"
	"github.com/maliboot/maligo-skeleton/user/client/req"
	"github.com/maliboot/maligo-skeleton/user/infra/repo"
	"github.com/maliboot/maligo-skeleton/user/infra/util"
)

func setupService(t *testing.T) (context.Context, *UserService) {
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

	svc := NewUserService(repo.NewUser(), util.DefaultPassword(), util.DefaultToken())
	return ctx, svc
}

func TestRegisterLoginMe(t *testing.T) {
	ctx, svc := setupService(t)

	// 注册
	user, err := svc.Register(ctx, &req.RegisterReq{Account: "Alice@Example.com", Password: "secret123", Nickname: "Alice"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if user.ID == 0 || user.Account != "alice@example.com" {
		t.Fatalf("Register 结果 = %+v", user)
	}

	// 重复注册（账号大小写不敏感）
	if _, err := svc.Register(ctx, &req.RegisterReq{Account: "ALICE@example.com", Password: "secret123"}); err == nil {
		t.Fatal("重复注册应报错")
	} else {
		var ae *maliErr.AppError
		if !errors.As(err, &ae) || ae.Code != client.CodeUserAccountTaken {
			t.Fatalf("重复注册错误码应为 CodeUserAccountTaken, got %v", err)
		}
	}

	// 登录（账号大小写不敏感）
	login, err := svc.Login(ctx, &req.LoginReq{Account: "ALICE@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if login.Token == "" || login.User == nil || login.User.ID != user.ID {
		t.Fatalf("Login 结果 = %+v", login)
	}

	// 令牌可解析且身份一致
	claims, err := util.DefaultToken().Parse(login.Token)
	if err != nil {
		t.Fatalf("Parse token: %v", err)
	}
	if claims.UserID != user.ID {
		t.Fatalf("claims.UserID = %d, want %d", claims.UserID, user.ID)
	}

	// 密码错误
	if _, err := svc.Login(ctx, &req.LoginReq{Account: "alice", Password: "wrong"}); err == nil {
		t.Fatal("密码错误应报错")
	} else {
		var ae *maliErr.AppError
		if !errors.As(err, &ae) || ae.Code != maliErr.CodeUserLoginFailed {
			t.Fatalf("密码错误码应为 CodeUserLoginFailed, got %v", err)
		}
	}

	// 查当前用户
	me, err := svc.Me(ctx, user.ID)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if me.ID != user.ID || me.Account != "alice@example.com" {
		t.Fatalf("Me 结果 = %+v", me)
	}
}

func TestLoginAccountNotFound(t *testing.T) {
	ctx, svc := setupService(t)

	_, err := svc.Login(ctx, &req.LoginReq{Account: "nobody", Password: "secret123"})
	var ae *maliErr.AppError
	if !errors.As(err, &ae) || ae.Code != maliErr.CodeUserLoginFailed {
		t.Fatalf("账号不存在应返回 CodeUserLoginFailed（防账号枚举）, got %v", err)
	}
}
