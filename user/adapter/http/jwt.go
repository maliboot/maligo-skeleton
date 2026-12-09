// Package http 是 user 上下文的 HTTP 入口：只做协议转换（绑参 → 校验 → app →
// 响应），业务规则在 app / domain。
package http

import (
	"context"
	"strings"

	"go.laravel.com/web"

	maliErr "github.com/maliboot/maligo/error"
	"github.com/maliboot/maligo/response"

	"github.com/maliboot/maligo-skeleton/services"
)

// identityKey 是身份载荷在 request context 中的键。
type identityKey struct{}

// Identity 是 JWT 解析出的身份载荷。
type Identity struct {
	UserID int64 `json:"userId"`
}

// auth 是 JWT Bearer 中间件实现。
type auth struct{}

// Auth 返回 JWT Bearer 中间件（web.Middleware）：校验 Authorization: Bearer
// <token>，通过后把身份载荷写入 request context 并放行，否则直接返回统一错误
// 响应。注解里用 user/adapter/http.Auth 引用（生成器会调用 Auth()）。
func Auth() web.Middleware {
	return &auth{}
}

// Handle 实现 web.Middleware。
func (a *auth) Handle(r *web.Request, next web.Next) *web.Response {
	id, err := a.identity(r)
	if err != nil {
		return response.JSONError(err)
	}
	return next(WithIdentity(r, id))
}

// identity 从请求里解析并校验 Bearer token。签发与鉴权共用同一个 Token
// 实例（由组合根装配进 services，避免构造时各取一个默认实例）。
func (a *auth) identity(r *web.Request) (*Identity, error) {
	tokenStr, err := BearerToken(r)
	if err != nil {
		return nil, err
	}
	claims, err := services.From(r).Token.Parse(tokenStr)
	if err != nil {
		return nil, err
	}
	return &Identity{UserID: claims.UserID}, nil
}

// BearerToken 从 Authorization 头提取 Bearer token。
func BearerToken(r *web.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", maliErr.New(maliErr.CodeUserUnauthorized)
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", maliErr.New(maliErr.CodeUserUnauthorized)
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", maliErr.New(maliErr.CodeUserUnauthorized)
	}
	return token, nil
}

// WithIdentity 把身份载荷写入 request context。
func WithIdentity(r *web.Request, id *Identity) *web.Request {
	return r.WithContext(context.WithValue(r.Context(), identityKey{}, id))
}

// IdentityFrom 从 context 读取身份载荷。
func IdentityFrom(ctx context.Context) (*Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(*Identity)
	return id, ok
}
