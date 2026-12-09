// Package bootstrap 是组合根：把驱动、路由、迁移、种子、服务与命令装配成
// laravel.Options，业务逻辑不放在这里。
package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"github.com/maliboot/maligo-skeleton/commands"
	"github.com/maliboot/maligo-skeleton/routes"
	"github.com/maliboot/maligo-skeleton/services"
	"github.com/maliboot/maligo-skeleton/user/infra/migration"
	"github.com/maliboot/maligo-skeleton/user/infra/seeder"
)

// Options 返回 laravel 应用的装配选项。
//
// 注解 #[Controller("/api/user")] 已携带完整路径前缀，因此路由挂在
// Routes.Bare（无额外前缀/中间件栈）上，避免与 Routes.API 默认的 /api
// 前缀叠加。
func Options() laravel.Options {
	return laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Routes:     laravel.Routes{Bare: routes.API},
		Migrations: migration.All,
		Seeders:    seeder.All,
		Services:   laravel.BuildServices(services.New),
		Commands:   commands.All(),
	}
}
