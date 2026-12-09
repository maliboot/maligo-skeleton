// Package resp 定义 user 上下文的出参，嵌入 maligo 的 resp.Resp 基类作标记。
package resp

import (
	"time"

	maligoResp "github.com/maliboot/maligo/resp"

	"github.com/maliboot/maligo-skeleton/user/client/enum"
)

// UserResp 是用户视图，也是跨上下文可见的用户数据。
type UserResp struct {
	maligoResp.Resp
	ID        int64           `json:"id"`
	Account   string          `json:"account"`
	Nickname  string          `json:"nickname"`
	Status    enum.UserStatus `json:"status"`
	CreatedAt time.Time       `json:"createdAt"`
}
