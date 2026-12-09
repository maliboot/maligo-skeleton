// Package migration 定义 user 上下文的数据库迁移。
package migration

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// All 是 user 上下文的数据表迁移。
var All = []db.Migration{
	{Name: "2026_12_09_000000_create_users_table", Run: createUsersTable},
}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("account").Length(64).Unique()
		table.String("password_hash")
		table.String("nickname").Length(32)
		table.TinyInteger("status")
		table.Timestamp("last_login_at").Nullable()
		table.Timestamps()
		table.SoftDeletes()
	})
}
