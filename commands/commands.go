// Package commands 注册应用的自定义命令行命令。
package commands

import (
	laravel "go.laravel.com"

	"github.com/maliboot/maligo/route"
)

// All 返回应用注册的命令，含 maligo 的注解路由生成器
// （maligo:route:generate）。
func All() []laravel.Command {
	return []laravel.Command{
		&route.Generate{},
	}
}
