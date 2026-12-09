package http

import (
	"go.laravel.com/web"
)

// #[Controller("/api/user")]
type UserController struct{}

// #[RequestMapping("register", "post")]
func (c *UserController) Register(r *web.Request) *web.Response {
	return c.register(r)
}

// #[RequestMapping("login", "post")]
func (c *UserController) Login(r *web.Request) *web.Response {
	return c.login(r)
}

// #[RequestMapping("get", "get")]
func (c *UserController) Get(r *web.Request) *web.Response {
	return c.get(r)
}
