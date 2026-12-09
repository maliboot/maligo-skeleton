package util

import (
	"context"
	"strings"
	"testing"
)

func TestPasswordHashVerify(t *testing.T) {
	p := DefaultPassword()

	hash, err := p.Hash(context.Background(), "secret123")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$2y$") {
		t.Fatalf("Hash 应以 $2y$ 开头, got %q", hash)
	}

	if !p.Verify(context.Background(), "secret123", hash) {
		t.Fatal("正确密码应校验通过")
	}
	if p.Verify(context.Background(), "wrong", hash) {
		t.Fatal("错误密码不应校验通过")
	}
}
