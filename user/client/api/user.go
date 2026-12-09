// Package api 定义 user 上下文对其他上下文暴露的用例契约。
// 其他上下文只依赖本包与 client/req、client/resp，不依赖 user 的
// application / domain / infra。
package api

import (
	"context"

	"github.com/maliboot/maligo-skeleton/user/client/resp"
)

// UserService 是 user 上下文对外暴露的契约接口示例。
type UserService interface {
	// FindByID 按 ID 返回用户视图，找不到时返回错误。
	FindByID(ctx context.Context, id int64) (*resp.UserResp, error)
}
