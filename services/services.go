// Package services 是应用服务的组合根：把 infra 装配成 app，供 adapter 通过
// From 从请求上下文取出。
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/maliboot/maligo-skeleton/user/app"
	"github.com/maliboot/maligo-skeleton/user/infra/repo"
	"github.com/maliboot/maligo-skeleton/user/infra/util"
)

// Services 聚合各上下文的应用服务，供 handler 通过 From 获取。
type Services struct {
	UserService *app.UserService
}

// New 装配服务：infra（repo/util）→ app。返回值为值类型，
// laravel.BuildServices 会取其指针注册，供 ServicesOf[*Services] 取出。
func New(_ *config.Env, _ *laravel.App) Services {
	return Services{
		UserService: app.NewUserService(
			repo.NewUser(),
			util.DefaultPassword(),
			util.DefaultToken(),
		),
	}
}

// From 从 context 取出已装配的服务。
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
