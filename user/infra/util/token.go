package util

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	maliErr "github.com/maliboot/maligo/error"
)

// Secret 是演示用 JWT 签名密钥。真实项目应从环境变量 / 密钥管理读取，
// 且签发与解析必须使用同一密钥。
const Secret = "maligo-skeleton-demo-secret"

// Claims 是 JWT 身份载荷。
type Claims struct {
	UserID int64 `json:"userId"`
	jwt.RegisteredClaims
}

// Token 签发与解析 JWT。
type Token struct {
	secret []byte
}

// NewToken 用指定密钥构造令牌工具。
func NewToken(secret string) *Token {
	return &Token{secret: []byte(secret)}
}

// DefaultToken 返回使用演示密钥的令牌工具。
func DefaultToken() *Token {
	return NewToken(Secret)
}

// Issue 签发令牌，返回 token 与过期时间。
func (t *Token) Issue(userID int64, ttl time.Duration) (string, time.Time, error) {
	now := time.Now()
	expire := now.Add(ttl)
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expire),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expire, nil
}

// Parse 解析并校验令牌，区分过期（11003）与非法（11002）。
func (t *Token) Parse(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, maliErr.New(maliErr.CodeUserTokenInvalid)
		}
		return t.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, maliErr.New(maliErr.CodeUserSessionExpired)
		}
		return nil, maliErr.New(maliErr.CodeUserTokenInvalid)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid || claims.UserID == 0 {
		return nil, maliErr.New(maliErr.CodeUserTokenInvalid)
	}
	return claims, nil
}
