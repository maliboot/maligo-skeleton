package util

import (
	"errors"
	"testing"
	"time"

	maliErr "github.com/maliboot/maligo/error"
)

func TestTokenIssueParse(t *testing.T) {
	tokens := DefaultToken()

	token, expire, err := tokens.Issue(42, time.Hour)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if token == "" {
		t.Fatal("token 不应为空")
	}
	if !expire.After(time.Now()) {
		t.Fatalf("expire 应在未来, got %v", expire)
	}

	claims, err := tokens.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != 42 {
		t.Fatalf("UserID = %d, want 42", claims.UserID)
	}
}

func TestTokenParseInvalid(t *testing.T) {
	tokens := DefaultToken()

	_, err := tokens.Parse("not-a-token")
	if err == nil {
		t.Fatal("非法 token 应报错")
	}
	var ae *maliErr.AppError
	if !errors.As(err, &ae) || ae.Code != maliErr.CodeUserTokenInvalid {
		t.Fatalf("非法 token 错误码应为 CodeUserTokenInvalid, got %v", err)
	}
}

func TestTokenParseExpired(t *testing.T) {
	tokens := DefaultToken()

	token, _, err := tokens.Issue(1, -time.Minute)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}

	_, err = tokens.Parse(token)
	var ae *maliErr.AppError
	if !errors.As(err, &ae) || ae.Code != maliErr.CodeUserSessionExpired {
		t.Fatalf("过期 token 错误码应为 CodeUserSessionExpired, got %v", err)
	}
}

func TestTokenParseWrongSecret(t *testing.T) {
	tokens := NewToken("other-secret")

	token, _, err := DefaultToken().Issue(1, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tokens.Parse(token); err == nil {
		t.Fatal("用错误密钥解析应报错")
	}
}
