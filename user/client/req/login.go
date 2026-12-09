package req

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	maligoReq "github.com/maliboot/maligo/req"
)

// LoginReq 是密码登录入参。
type LoginReq struct {
	maligoReq.Req
	Account  string `json:"account"`
	Password string `json:"password"`
}

// Rules 声明登录入参的校验规则。
func (q *LoginReq) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Account, rule.Required, rule.Max(64)),
		rule.Field(&q.Password, rule.Required, rule.Max(72)),
	)
}
