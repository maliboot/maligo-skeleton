# maligo 后端架构规范

- **文档版本：** 1.0.0
- **适用范围：** 基于 maligo 框架的 Go 后端项目（本仓库 `maligo-skeleton` 是参考实现）
- **架构模式：** 简化 COLA 四层（adapter / app / domain / infra）+ client + 模块化单体
- **核心原则：** 业务边界清晰、依赖方向明确、技术细节交给 Laravel Go

> 本文件是架构规范唯一来源。AI 编码助手先读同目录 [llms.txt](llms.txt)（速查索引）。
> 历史参考：基准框架 mago 的规范见 `../easybot-cloud/mago/demo/README.md`；本项目有明确定制，冲突时以本文件为准。

---

## 1. 架构总览

maligo 是在 mago/EasyGo 基础上做的一次「减法 + 换底」：

- **减法**：去掉 DDD 的重量级仪式 —— domain Gateway 接口代理、Cmd/Qry 读写分离、Entity、wire DI、dto/vo 命名。
- **换底**：底层 hertz/gorm/queuex 换成 **Laravel Go**（`go.laravel.com`）的 net/http、model、validation、hash、pagination、queue、task、file storage、logging。

保留的是 COLA 的**四层结构**（作为组织纪律）和 **client 契约包**（作为跨上下文边界）。

```text
                  外部请求（HTTP）
                      |
                      v
            +--------------------+
            |  adapter   入口     |
            |  HTTP handler      |
            +---------+----------+
                      | 调用
                      v
            +--------------------+
            |  app      用例编排  |
            |  UserService       |
            +---------+----------+
                      | 直接调用（无接口代理）
                      v
            +--------------------+
            |  infra    技术实现  |
            |  repo / do / util  |
            +--------------------+
                      底层：Laravel Go（net/http、model、hash…）

   domain 为可选极简层：只放纯业务规则，不定义 Gateway、不依赖外层。
   client 为契约包：req / resp / enum / error / api，跨上下文只依赖这里。
```

- **adapter** 只做协议转换与参数校验，调用 app。
- **app** 编排用例，**直接依赖 infra**（repo/util），不经过 domain 接口。
- **domain** 可选：出现业务不变量、状态流转才建，只放纯规则。
- **infra** 承载数据访问与第三方能力（do / repo / util）。
- **组合根**：`bootstrap/app.go` + `services/services.go`（手工装配，无 wire）。

---

## 2. 项目目录结构

```text
maligo-skeleton/
├── go.mod                 # module github.com/maliboot/maligo-skeleton
│                          #   replace github.com/maliboot/maligo => ../maligo
├── main.go                # laravel.Run(bootstrap.Options())
├── bootstrap/
│   └── app.go             # Options()：路由文件 / DB / BuildServices + 注册 maligo 命令
├── routes/
│   ├── api.go             # 手写路由
│   └── generated.go       # 生成物：maligo:route:generate 扫注解生成
├── services/
│   └── services.go        # Services 结构 + New()：装配 repo→app
├── commands/
│   └── commands.go        # 注册命令（含 maligo:route:generate）
└── user/                  # user 限界上下文
    ├── adapter/http/      # 入口：user.go / jwt.go / route.go
    ├── app/               # 用例：user.go
    ├── domain/            # 极简聚合：user.go（纯规则）
    ├── infra/
    │   ├── repo/          # 仓储：user.go
    │   ├── do/db/         # 表结构：user.go
    │   ├── util/          # 纯工具：password.go / token.go
    │   ├── migration/     # 建表
    │   └── seeder/        # 种子
    └── client/            # 契约：api/ req/ resp/ enum/ error.go
```

### 目录职责

| 目录 | 职责 |
|---|---|
| `bootstrap/` `services/` `routes/` `commands/` | 组合根：只装配、不写业务 |
| `<ctx>/adapter/` | 入口适配器，按协议分子目录（http/），文件按业务对象命名 |
| `<ctx>/app/` | 用例编排，实现 client/api 的接口 |
| `<ctx>/domain/` | 可选极简聚合（纯规则，无 Gateway） |
| `<ctx>/infra/` | repo（一个 DO 一个 repo）、do/、util/、migration/、seeder/ |
| `<ctx>/client/` | 跨上下文契约：api/ req/ resp/ enum/ error.go |

---

## 3. 层与依赖方向

依赖方向单向向内，**无接口倒置**：

| 依赖 | 允许 | 说明 |
|---|---|---|
| adapter → app | ✅ | 入口调用用例 |
| app → infra | ✅ | 用例直接用 repo/util（**不经过 domain Gateway**） |
| app → domain | ✅ | 需要领域规则时加载聚合 |
| infra → domain | ✅ | repo 读写时构造/还原聚合 |
| domain → 任何外层 | ❌ | domain 只放纯规则，不 import adapter/app/infra/client |
| `<ctx>` 任意层 → 装配层（bootstrap/services/routes/commands） | ❌ | 装配只在组合根 |

规则：

1. 不为「依赖倒置」而建 Gateway 接口 —— app 直接用 infra 的 repo。
2. domain 只在有真实业务规则时建，且不定义接口、不依赖技术框架。
3. client 只放接口/req/resp/enum/错误码，不 import domain/app/infra。

---

## 4. 命名规范

| 类型 | 命名 | 示例 |
|---|---|---|
| 入参 | `client/req`，类型 `XxxReq` | `register.go` → `RegisterReq` |
| 出参 | `client/resp`，类型 `XxxResp` | `user.go` → `UserResp` |
| 表结构 | `infra/do/db`，嵌 `do.DataObject` | `user.go` → `User` |
| 仓储 | `infra/repo`，嵌 `repo.AbstractRepository[DO]` | `user.go` → `User` |
| 领域聚合 | `domain`，纯规则 | `user.go` → `User` |

约束：

1. **不用** `dto`/`vo`/`AbstractDTO`/`AbstractViewObject`，统一 `req`/`resp`。
2. **目录一律单数**：`repo`/`do`/`migration`/`seeder`（不用 `repos`/`dos`/`migrations`）。
3. 一文件一核心 struct；文件名全小写单词直连（`useraddress.go`），禁 `utils.go`/`helper.go` 泛名。
4. JSON 字段一律小驼峰（`pageIndex`）；库表 snake_case（`page_index`），映射在 DO 的 `db` tag。

---

## 5. 路由（RPC 动作 + 注解）

路由采用 **RPC 动作风格**，非 RESTful：

| 类型 | 形状 | 示例 |
|---|---|---|
| 动作 | `/api/<ctx>/<动作>` | `/api/user/register`、`/api/user/login`、`/api/user/get` |

规则：

1. **去 `v1` 前缀**、**仅 GET/POST**（查询 GET、变更 POST）、**id 走 body/query**，路径不放 `{id}`。
2. 资源/动作用小驼峰，禁止 kebab/snake。
3. 标准动作：`get` / `getByIds` / `list` / `listPage` / `create` / `update` / `delete` + 特定动作（`login`/`register`/`pay`/`cancel` 等）。

### 注解路由

入口在 `<ctx>/adapter/http/route.go` 用注释注解声明：

```go
// #[Controller("/api/user")]
type UserController struct{}

// #[RequestMapping("register", "post")]
func (c *UserController) Register(r *web.Request) *web.Response { return c.register(r) }

// #[RequestMapping("get", "get", auth: "jwt")]
func (c *UserController) Get(r *web.Request) *web.Response { return c.get(r) }
```

跑 `maligo:route:generate`（命令注册在 `commands/commands.go`）生成 `routes/generated.go`：

```go
route.Post("/api/user/register", (&http.UserController{}).Register)
route.Get("/api/user/get", http.Auth, (&http.UserController{}).Get)
```

- `#[Controller]` 参数：`prefix` / `auth` / `middlewares`。
- `#[RequestMapping]` 参数：`path` / `methods` / `auth` / `middlewares`。
- `auth`/`middlewares` 挂中间件（如 JWT 鉴权），生成在 handler 之前。
- 改完注解必跑 `go run . maligo:route:generate --force`，提交生成物。

---

## 6. 响应与错误码

响应统一信封，成功 `code=0`：

```json
{ "code": 0, "msg": "ok", "data": { ... } }
```

- **HTTP 恒为 200**，仅服务器异常 `10005` 返回 500。
- 列表 `data = { list, total, pageIndex, pageSize }`（`pagination.PageResp[T]`）。

### 错误码

5 位 int：前 2 位模块 + 后 3 位顺序。模块：`10`=common、`11`=user、`12`=billing …（按需扩展）。

扩展只在 `client/error.go` 注册，码↔msg 一一对应：

```go
const (
    ErrPasswordWrong client.ErrorCode = 11001 // 用户名或密码错误
    ErrAccountTaken  client.ErrorCode = 11006 // 账号已被注册
)

func init() {
    client.InitErrorCodeMsg(ErrPasswordWrong, "用户名或密码错误")
    client.InitErrorCodeMsg(ErrAccountTaken, "账号已被注册")
}
```

---

## 7. 数据访问（do / repo）

- **DO**：`infra/do/db/user.go`，嵌 maligo `do.DataObject`（自带 `id`/`created_at`/`updated_at`/`deleted_at` 软删）。
- **repo**：`infra/repo/user.go`，嵌 `repo.AbstractRepository[do.User]`，**一个 DO 只对应一个 repo**（读写都挂它）。

约定：

1. 写路径：repo 返回/接收 `domain.User`（聚合），内部做 DO↔聚合映射。
2. 读路径：repo 的读方法直查列、直接返回 `client/resp`（轻量 CQRS，不加载聚合）。
3. 分页用 `repo` 的分页（Laravel Go `pagination.Paginator` → `pagination.PageResp`），不手写 LIMIT/OFFSET。
4. 删除一律软删除（写 `deleted_at`），查询自动过滤已删。
5. 事务：需要多处写时用 `db.Transaction`，句柄经 ctx 传递。

---

## 8. 认证与令牌（JWT）

- 登录成功后签发 JWT（`golang-jwt` HS256，有效期按需，示例 20h）。
- 受保护接口在注解上挂 `auth`/`middlewares`，或手写路由挂 `jwt.Auth` 中间件。
- 中间件实现：`adapter/http/jwt.go` —— 提取 `Authorization: Bearer <token>`、解析校验、注入身份载荷。
- 错误码：`11002` 非法 token、`11003` 过期、`11004` 缺 token。

---

## 9. 校验（Laravel Go）

入参 `req` 上定义声明式规则，handler 一行完成「绑定 + 校验」：

```go
type RegisterReq struct {
    req.Req
    Account  string `json:"account"`
    Password string `json:"password"`
}

func (f *RegisterReq) Rules() validation.Rules {
    return validation.For(f,
        rule.Field(&f.Account, rule.Required, rule.Max(64)),
        rule.Field(&f.Password, rule.Required, rule.Min(8)),
    )
}

// handler
form, err := r.Validate[RegisterReq]()
if err != nil { return web.Fail(err) }
```

- 字段用 `&f.Field` 指针引用 → 拼错字段名编译期报错。
- 自动校验 Go 类型（string 字段收到数字自动失败）。

---

## 10. maligo 框架模块

maligo（`github.com/maliboot/maligo`）是独立框架库，模块清单：

| 模块 | 作用 | 底层 |
|---|---|---|
| `error` | `AppError` + 5 位码 + 码↔msg 注册 | — |
| `response` | `Resp{code,msg,data}` + `Ok`/`Fail` | `web.JSON` |
| `pagination` | `PageResp[T]` | `pagination.Paginator` |
| `req` / `resp` | 入参/出参基类 | — |
| `do` / `repo` | 数据对象 + 仓储 | `model.Query` + `db.Transaction` |
| `route` | `maligo:route:generate` 注解路由生成器 | `routing.Router` + `go/ast` |
| `monitor` | OS 运行时监控 | gopsutil + `runtime/metrics` |
| `mask` | 数据脱敏/加签（RSA + 3DES） | 标准库 crypto |
| `emqx` | MQTT | paho.mqtt.golang |

**不提供**（Laravel Go 已有原生替代，直接用）：校验（validation）、hashing、队列（queue）、并发（task）、文件（file storage）、日志（log）、HTTP 客户端（httpclient）。

---

## 11. AI Agent 开发约束

开发前必读本文件 + `llms.txt`。必须遵守：四层命名（`adapter`/`app`/`domain`/`infra`）、依赖方向、req/resp 命名、RPC 路由、`{code,msg,data}`、5 位错误码、一个 DO 一个 repo、注解路由、ctx 透传。

开发后检查：

- [ ] 依赖方向是否 `adapter → app → infra`，未重建 Gateway 接口
- [ ] 命名是否 req/resp、目录单数
- [ ] 响应是否 `{code,msg,data}`、错误码是否 5 位且注册
- [ ] 路由是否 RPC 动作风格、注解是否重新生成
- [ ] 是否 `gofmt -l .` + `go build ./...` + `go test ./...` 通过

若现有架构无法满足需求，先说明原因与调整建议，未确认不动手。

---

## 12. 参考资料

- Laravel Go：https://laravel.com/go/docs
- maligo 框架：`github.com/maliboot/maligo`
- 历史参考（mago 规范）：`../easybot-cloud/mago/demo/README.md`
- 约定参考（OpenEBot）：`../easybot-cloud/OpenEBot/api/AGENTS.md`
