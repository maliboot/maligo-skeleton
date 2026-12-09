// main 是 maligo-skeleton 的入口：装配 laravel 应用并运行。
package main

import (
	laravel "go.laravel.com"

	"github.com/maliboot/maligo-skeleton/bootstrap"
)

func main() {
	laravel.Run(bootstrap.Options())
}
