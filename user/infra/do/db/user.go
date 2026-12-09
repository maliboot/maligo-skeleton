// Package db 定义 user 上下文的持久化 DO，只描述存储结构与列约束，
// 不承载业务行为。
package db

import (
	"time"

	"github.com/maliboot/maligo/do"
)

// 用户状态（存储层 int8）。
const (
	// StatusDisabled 已停用。
	StatusDisabled int8 = 0
	// StatusActive 启用中。
	StatusActive int8 = 1
)

// User 是用户表的持久化 DO，嵌入 maligo 的 do.DataObject
// （自带 id / created_at / updated_at / deleted_at）。
type User struct {
	do.DataObject

	Account      string     `json:"account" db:"account"`
	PasswordHash string     `json:"passwordHash" db:"password_hash"`
	Nickname     string     `json:"nickname" db:"nickname"`
	Status       int8       `json:"status" db:"status"`
	LastLoginAt  *time.Time `json:"lastLoginAt" db:"last_login_at"`
}

// TableName 覆盖默认表名。
func (User) TableName() string { return "users" }
