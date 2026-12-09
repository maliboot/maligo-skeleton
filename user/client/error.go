// Package client 是 user 上下文对外共享的契约：错误码、入参、出参与跨上下文接口。
package client

import (
	maliErr "github.com/maliboot/maligo/error"
)

// 用户模块错误码（11xxx）。10=common、11=user 的前缀由 maligo 框架定义，
// 11001~11005 已被框架占用，这里从 11006 起扩展 user 上下文的业务错误码。
const (
	// CodeUserAccountTaken 账号已被注册。
	CodeUserAccountTaken = 11006
	// CodeUserNotFound 用户不存在。
	CodeUserNotFound = 11007
)

func init() {
	maliErr.InitErrorCodeMsg(CodeUserAccountTaken, "账号已被注册")
	maliErr.InitErrorCodeMsg(CodeUserNotFound, "用户不存在")
}
