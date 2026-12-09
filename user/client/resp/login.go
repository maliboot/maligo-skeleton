package resp

import (
	"time"

	maligoResp "github.com/maliboot/maligo/resp"
)

// LoginResp 是密码登录成功返回的令牌视图。
type LoginResp struct {
	maligoResp.Resp
	Token  string    `json:"token"`
	Expire time.Time `json:"expire"`
	User   *UserResp `json:"user"`
}
