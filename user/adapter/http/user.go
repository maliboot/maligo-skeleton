package http

import (
	"go.laravel.com/web"

	maliErr "github.com/maliboot/maligo/error"
	"github.com/maliboot/maligo/response"

	"github.com/maliboot/maligo-skeleton/services"
	"github.com/maliboot/maligo-skeleton/user/client/req"
)

// register 注册账号：req{account,password,nickname} → resp{user}。
func (c *UserController) register(r *web.Request) *web.Response {
	form, err := r.Validate[req.RegisterReq]()
	if err != nil {
		return invalidParams(err)
	}

	user, err := services.From(r).UserService.Register(r, &form)
	if err != nil {
		return response.JSONError(err)
	}
	return response.JSON(map[string]any{"user": user})
}

// login 密码登录：req{account,password} → resp{token,expire,user}。
func (c *UserController) login(r *web.Request) *web.Response {
	form, err := r.Validate[req.LoginReq]()
	if err != nil {
		return invalidParams(err)
	}

	login, err := services.From(r).UserService.Login(r, &form)
	if err != nil {
		return response.JSONError(err)
	}
	return response.JSON(login)
}

// get 查当前用户：由 auth 中间件注入身份 → resp{user}。
func (c *UserController) get(r *web.Request) *web.Response {
	id, ok := IdentityFrom(r.Context())
	if !ok {
		return response.JSONError(maliErr.New(maliErr.CodeUserUnauthorized))
	}

	user, err := services.From(r).UserService.Me(r, id.UserID)
	if err != nil {
		return response.JSONError(err)
	}
	return response.JSON(map[string]any{"user": user})
}

// invalidParams 把绑定/校验错误统一成 10004（非法的参数）。
func invalidParams(err error) *web.Response {
	return response.JSONError(maliErr.NewMsg(maliErr.CodeInvalidParams, err.Error()))
}
