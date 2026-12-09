# maligo-skeleton 交付报告

模块 `github.com/maliboot/maligo-skeleton`，`replace github.com/maliboot/maligo => ../maligo`，
`go build ./...` / `go test -count=1 ./...` / `gofmt -l .` 全部通过；注册/登录/查当前用户三个
接口已用真实 sqlite + HTTP 端到端验证。

## 三个用例怎么实现

- **注册 `POST /api/user/register`**：`adapter/http` 里 `r.Validate[req.RegisterReq]()`
  绑参 + 校验（`client/req` 的 `Rules()`）→ `app.UserService.Register`：账号规范化去重
  （`repo.ExistsByAccount`）→ `util.Password.Hash`（Laravel Go hash/bcrypt）→
  `domain.NewUser` 纯规则 → `repo.Create` 落库 → 读直出 `resp.UserResp`。
  重复账号返回 `11006 账号已被注册`。
- **密码登录 `POST /api/user/login`**：`r.Validate[req.LoginReq]()` → `app.UserService.Login`：
  `repo.FindByAccount`（账号大小写不敏感）→ `domain.CanLogin` → `util.Password.Verify` →
  `util.Token.Issue`（golang-jwt HS256，20h）→ `resp.LoginResp{token,expire,user}`。
  账号不存在/密码错误统一 `11001 用户或密码错误`（防枚举）。
- **查当前用户 `GET /api/user/get`**：JWT 鉴权 → `app.UserService.Me` → `repo.FindByID`
  → `resp.UserResp`。鉴权在 `adapter/http/jwt.go`：`BearerToken` 提取 + `util.Token.Parse`
  校验（非法 `11002` / 过期 `11003` / 缺 token `11004`），提供 `web.Middleware`（`Auth()`）
  与身份载荷 `Identity`。鉴权挂在注解 `auth: "user/adapter/http.Auth"` 上，由
  `maligo:route:generate` 生成 `.Middleware(http.Auth())`，`get` handler 只从 context 读身份。

响应统一 `{code,msg,data}`，成功 `code=0`；HTTP 恒 200，仅 `10005` 500。

## 复用了哪些 maligo 模块

- `error`：`AppError` + 5 位错误码 + `InitErrorCodeMsg`（client 扩展 `11006/11007`）。
- `response`：`Resp` 信封 + `JSON` / `JSONError`，handler 直接返回 `*web.Response`。
- `req` / `resp`：入参嵌 `req.Req`、出参嵌 `resp.Resp` 基类。
- `do`：`do.DataObject`（id/created_at/updated_at/deleted_at）。
- `repo`：`AbstractRepository[do.User]`（CRUD/软删/`Find`/`First`/`Create`），
  仓储直接操作 DO，读路径直出 resp。
- `route`：`maligo:route:generate` 命令 + mbast 扫描器（见下）。
- 未用到的 `pagination.PageResp` 已按约定保留（分页时可用）。

## 注解路由怎么跑通

`user/adapter/http/route.go`：

```go
// #[Controller("/api/user")]
type UserController struct{}

// #[RequestMapping("register", "post")]
func (c *UserController) Register(r *web.Request) *web.Response { return c.register(r) }
// ... login 同理
// #[RequestMapping(path: "get", methods: "get", auth: "user/adapter/http.Auth")]
func (c *UserController) Get(r *web.Request) *web.Response { return c.get(r) }
```

`commands/commands.go` 注册 `&route.Generate{}`，运行：

```sh
go run . maligo:route:generate --dir . --out routes/generated.go --force
```

生成 `routes/generated.go`（3 条）：

```go
route.Post("/api/user/register", (&http.UserController{}).Register)
route.Post("/api/user/login",   (&http.UserController{}).Login)
route.Get("/api/user/get",      (&http.UserController{}).Get).Middleware(http.Auth())
```

`bootstrap.Options` 把该入口挂在 `Routes.Bare`（注解已含完整 `/api` 前缀，
避免与 `Routes.API` 默认 `/api` 前缀叠加）。

## 修复的问题（maligo）

maligo `route/tmpl.go` 生成文件的函数注释里含字面量 `#[Controller]/#[RequestMapping]`，
mbast 扫描器会把这些注释再解析为注解，导致**二次 `--force` 重新生成时**把 `routes`
包自身当成有 `#[Controller]` 的节点，输出 `import "…/routes"` 自引用（import cycle）。
已修复：模板注释改用不含 `#[…]` 的措辞，同时扫描器跳过 `generated.go` / `*_gen.go`；
生成结果经 `go/format` 规范化，多次 `--force` 字节级一致。顺带修掉了本仓库
`bootstrap/app.go` 注释里同类字面量（否则 `routes` ↔ `bootstrap` 互相 import 成环）。
注解已支持 `auth`（单个中间件引用）与 `middlewares`（逗号分隔多个）参数，生成
`.Middleware(...)` 挂载。
