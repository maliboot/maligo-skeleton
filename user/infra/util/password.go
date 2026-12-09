// Package util 是 user 上下文的纯工具类：无 DO、无状态纯计算。
package util

import (
	"context"

	"go.laravel.com/hash"
)

// Password 是密码散列/校验工具，底层用 Laravel Go 的 hash（bcrypt）。
type Password struct {
	hasher hash.Hasher
}

// DefaultPassword 返回使用默认成本因子的密码工具。
func DefaultPassword() *Password {
	return &Password{hasher: hash.Hasher{}}
}

// Hash 生成密码散列。纯计算，不消费 ctx。
func (p *Password) Hash(_ context.Context, raw string) (string, error) {
	return p.hasher.Make(raw)
}

// Verify 校验明文密码与散列是否匹配。纯计算，不消费 ctx。
func (p *Password) Verify(_ context.Context, raw, hashed string) bool {
	return hash.Check(raw, hashed)
}
