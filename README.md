# maligo-skeleton

基于 [maligo](https://github.com/maliboot/maligo)（底层 Laravel Go）的 **user 示例项目**，
是 maligo 框架的第一个消费者，验证其 error / response / pagination / req / resp / do /
repo / route 模块可用。

## 快速开始

```bash
# 1. 准备本地环境（sqlite 相对路径）
cp .env.example .env
mkdir -p database

# 2. 建表 + 种子（张三 / 123456）
go run . migrate
go run . db:seed

# 3. 启动服务
go run . serve --port 8080
```

接口（RPC 动作风格，HTTP 恒为 200，成功 `code=0`）：

| 动作 | 路由 | 说明 |
|---|---|---|
| 注册 | `POST /api/user/register` | `{account,password,nickname}` → `{user}` |
| 密码登录 | `POST /api/user/login` | `{account,password}` → `{token,expire,user}` |
| 查当前用户 | `GET /api/user/get` | `Authorization: Bearer <token>` → `{user}` |

## 注解路由

`user/adapter/http/route.go` 用 `#[Controller("/api/user")]` 与
`#[RequestMapping("动作", "get|post")]` 标记控制器与动作；`auth`（单个）/
`middlewares`（逗号分隔多个）参数可挂中间件，引用形如
`user/adapter/http.Auth`（自动 import + 调用 `Auth()`），运行：

```bash
go run . maligo:route:generate --dir . --out routes/generated.go --force
```

生成 `routes/generated.go` 中的路由注册（`route.Post/Get`，带中间件时追加
`.Middleware(...)`）。命令在 `bootstrap.Options.Commands` 中注册，由
`commands.All()` 提供。

## 目录结构（COLA 四层 + client）

```
├── main.go              # laravel.Run(bootstrap.Options())
├── bootstrap/app.go     # Options()：驱动/路由/迁移/种子/服务/命令
├── routes/api.go        # 路由入口（调用注解生成的 Generated）
├── routes/generated.go  # maligo:route:generate 生成
├── services/services.go # Services{UserService} + New() 装配（repo→app）
├── commands/commands.go # 注册 maligo:route:generate
└── user/
    ├── adapter/http/    # handler / JWT 中间件 / 注解落点
    ├── app/user.go      # UserService：Register / Login / Me
    ├── domain/user.go   # 极简聚合（纯规则，无 Gateway 接口）
    ├── infra/           # repo / do / util / migration / seeder
    └── client/          # api / req / resp / enum / error
```

## 验收

```bash
gofmt -l .    # 无输出
go build ./...
go test ./...
```
