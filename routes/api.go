// Package routes 注册应用的 HTTP 路由。
//
// 业务路由由 maligo:route:generate 扫描 Controller / RequestMapping 注解
// 生成到 generated.go；本文件是 bootstrap.Options 的路由入口。
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// API 注册 /api 前缀下的路由（由注解生成到 Generated）。
// 注解已携带完整路径前缀，因此挂在 Routes.Bare 上，避免前缀叠加。
func API(route *routing.Router, _ *config.Config) {
	Generated(route)
}
