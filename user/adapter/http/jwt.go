// Package http 是 user 上下文的 HTTP 入口：只做协议转换（绑参 → 校验 → app →
// 响应），业务规则在 app / domain。
package http

import (
	"context"
	"strings"

	"go.laravel.com/web"

	maliErr "github.com/maliboot/maligo/error"
	"github.com/maliboot/maligo/response"

	"github.com/maliboot/maligo-skeleton/user/infra/util"
)

// identityKey 是身份载荷在 request context 中的键。
type identityKey struct{}

// Identity 是 JWT 解析出的身份载荷。
type Identity struct {
	UserID int64 `json:"userId"`
}

// defaultTokens 与 services 共用同一密钥签发/解析。
var defaultTokens = util.DefaultToken()

// Auth 是 JWT Bearer 中间件：校验 Authorization: Bearer <token>，通过后把
// 身份载荷写入 request context 并放行，否则直接返回统一错误响应。
type Auth struct {
	tokens *util.Token
}

// NewAuth 构造 JWT 中间件。
func NewAuth() *Auth {
	return &Auth{tokens: util.DefaultToken()}
}

// Handle 实现 web.Middleware。
func (a *Auth) Handle(r *web.Request, next web.Next) *web.Response {
	id, err := a.identity(r)
	if err != nil {
		return response.JSONError(err)
	}
	return next(WithIdentity(r, id))
}

// identity 从请求里解析并校验 Bearer token。
func (a *Auth) identity(r *web.Request) (*Identity, error) {
	tokenStr, err := BearerToken(r)
	if err != nil {
		return nil, err
	}
	claims, err := a.tokens.Parse(tokenStr)
	if err != nil {
		return nil, err
	}
	return &Identity{UserID: claims.UserID}, nil
}

// BearerIdentity 是包级便捷函数，等价于 NewAuth().identity(r)。
// 注解生成的路由无法挂中间件，鉴权接口（get）在 handler 内调用它。
func BearerIdentity(r *web.Request) (*Identity, error) {
	return (&Auth{tokens: defaultTokens}).identity(r)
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
