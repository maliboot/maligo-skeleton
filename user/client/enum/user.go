// Package enum 定义 user 上下文对外暴露的枚举。
package enum

// UserStatus 是对外暴露的用户状态，与领域内的 Active 标记一一对应。
type UserStatus string

const (
	// UserStatusDisabled 已停用。
	UserStatusDisabled UserStatus = "disabled"
	// UserStatusActive 启用中。
	UserStatusActive UserStatus = "active"
)

// FromActive 把领域内的启用标记转换为对外枚举。
func FromActive(active bool) UserStatus {
	if active {
		return UserStatusActive
	}
	return UserStatusDisabled
}
