// Package req 定义 user 上下文的入参，嵌入 maligo 的 req.Req 基类，
// 并用 Laravel Go 的 Rules() 声明字段校验。
package req

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	maligoReq "github.com/maliboot/maligo/req"
)

// RegisterReq 是注册入参。
type RegisterReq struct {
	maligoReq.Req
	Account  string `json:"account"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

// Rules 声明注册入参的校验规则。
func (q *RegisterReq) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Account, rule.Required, rule.Max(64)),
		rule.Field(&q.Password, rule.Required, rule.Min(6), rule.Max(72)),
		rule.Field(&q.Nickname, rule.Max(32)),
	)
}
