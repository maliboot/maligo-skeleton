// Package domain 定义 user 的领域模型：只放纯规则，不依赖数据库、HTTP 等
// 技术实现，也没有 Gateway 接口（app 直接依赖 infra/repo + infra/util）。
package domain

import (
	"strings"
	"time"

	maliErr "github.com/maliboot/maligo/error"
)

// User 是用户聚合根，只表达业务状态与规则。
type User struct {
	ID           int64
	Account      string
	PasswordHash string
	Nickname     string
	Active       bool
	CreatedAt    time.Time
	LastLoginAt  *time.Time
}

// NewUser 创建新用户：账号规范化并校验必填项。
func NewUser(account, passwordHash, nickname string) (*User, error) {
	account = NormalizeAccount(account)
	if account == "" {
		return nil, maliErr.NewMsg(maliErr.CodeInvalidParams, "账号不能为空")
	}
	if passwordHash == "" {
		return nil, maliErr.NewMsg(maliErr.CodeInvalidParams, "密码不能为空")
	}

	return &User{
		Account:      account,
		PasswordHash: passwordHash,
		Nickname:     strings.TrimSpace(nickname),
		Active:       true,
	}, nil
}

// RestoreUser 由持久化数据恢复聚合，不做业务校验。
func RestoreUser(id int64, account, passwordHash, nickname string, active bool, createdAt time.Time, lastLoginAt *time.Time) *User {
	return &User{
		ID:           id,
		Account:      account,
		PasswordHash: passwordHash,
		Nickname:     nickname,
		Active:       active,
		CreatedAt:    createdAt,
		LastLoginAt:  lastLoginAt,
	}
}

// NormalizeAccount 统一账号写法，避免大小写与空白造成重复账号。
func NormalizeAccount(account string) string {
	return strings.ToLower(strings.TrimSpace(account))
}

// CanLogin 判断账号当前是否允许登录。领域层只使用框架内置错误码。
func (u *User) CanLogin() error {
	if !u.Active {
		return maliErr.NewMsg(maliErr.CodeUserAuthFailed, "账号已停用")
	}
	return nil
}

// MarkLoggedIn 记录一次成功登录，时间由调用方注入，便于测试。
func (u *User) MarkLoggedIn(at time.Time) error {
	if err := u.CanLogin(); err != nil {
		return err
	}
	u.LastLoginAt = &at
	return nil
}
