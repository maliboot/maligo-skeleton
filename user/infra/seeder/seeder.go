// Package seeder 定义 user 上下文的种子数据。
package seeder

import (
	"context"

	laravel "go.laravel.com"

	"github.com/maliboot/maligo-skeleton/user/domain"
	"github.com/maliboot/maligo-skeleton/user/infra/repo"
	"github.com/maliboot/maligo-skeleton/user/infra/util"
)

// All 是 user 上下文的种子数据。
var All = []laravel.Seeder{
	{Name: "users", Run: seedUsers},
}

// seedUsers 落一个种子账号「张三」。
func seedUsers(ctx context.Context) error {
	hash, err := util.DefaultPassword().Hash(ctx, "123456")
	if err != nil {
		return err
	}

	u, err := domain.NewUser("zhangsan", hash, "张三")
	if err != nil {
		return err
	}

	return repo.NewUser().Create(ctx, u)
}
