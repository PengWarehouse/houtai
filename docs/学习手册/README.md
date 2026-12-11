# Go 后端学习手册

> 面向"只写过 `func main() {}`"的读者。每个文件逐行注释，并标注**这个方法定义在哪、被谁调用、干什么用**。
>
> 手册只讲解，**不修改任何源码**。对照着 IDE 里的原文件看效果最好。

## 一、先建立整体印象

这个项目不是把所有代码塞进 `main.go`，而是按"职责"分了层，每层只干一件事：

```
cmd/            程序入口（main 包），只负责"装配"：把各层拼起来、启动
  ├── server/       启动 HTTP 服务
  └── migrate/      执行 SQL 建表

internal/       业务私有代码（外部项目不能 import）
  ├── config/       读配置
  ├── handler/      HTTP 层：收请求、验登录、解析参数、返回 JSON
  ├── service/      业务规则层：判断能不能登录、密码对不对、能不能建菜单
  ├── repository/   数据访问层：只写 SQL，不写业务规则
  └── auth/         JWT 签发与校验

pkg/            通用工具箱，任何项目都能用
  ├── httpx/        统一 JSON 响应 {code, message, data}
  └── password/     bcrypt 密码哈希
```

依赖方向是**单向**的，箭头只能向左：

```
cmd  →  handler  →  service  →  repository
          ↘           ↘
           config     auth / pkg
```

记住一句话：**handler 不碰 SQL，repository 不写业务判断**。所以改数据库只动 repository，改业务规则只动 service。

## 二、一次"登录"请求，代码是怎么跑的

浏览器 `POST /api/login`，服务端实际执行的顺序：

| 步骤 | 文件 : 函数 | 干什么 |
|---|---|---|
| 1 | `cmd/server/main.go : main` | 启动时调用 `handler.NewRouter` 注册所有路由 |
| 2 | `internal/handler/handler.go : NewRouter` | 把 `POST /api/login` 绑定到 `s.login` |
| 3 | `internal/handler/auth.go : login` | 收到请求，先检查登录服务是否可用 |
| 4 | `internal/handler/auth.go : decodeJSON` | 把请求体 JSON 解析成 `loginRequest` |
| 5 | `internal/service/auth.go : Login` | 业务判断：查用户 → 查状态 → 验密码 → 签 token |
| 6 | `internal/repository/user.go : ByUsername` | 按用户名查数据库 |
| 7 | `internal/repository/store.go : DB` | 拿到连接池执行 SQL |
| 8 | `internal/repository/user.go : scanUser` | 把查询结果扫描成 `User` 结构体 |
| 9 | `pkg/password/password.go : Verify` | bcrypt 比对明文密码和哈希 |
| 10 | `internal/auth/token.go : Issue` | 签发 JWT |
| 11 | `internal/repository/user.go : UpdateLastLogin` | 更新最后登录时间（失败只记日志） |
| 12 | `pkg/httpx/response.go : OK` | 输出 `{code:200, message:"ok", data:{token...}}` |

## 三、一次"带 token 的请求"，代码是怎么跑的

登录后浏览器每次请求都带 `Authorization: Bearer <token>`。以 `POST /api/menus` 为例：

| 步骤 | 文件 : 函数 | 干什么 |
|---|---|---|
| 1 | `internal/handler/handler.go : NewRouter` | 注册时用 `s.requireAuth(s.createMenu)` 包了一层 |
| 2 | `internal/handler/auth.go : requireAuth` | 门卫：取 header → 验 token → 把 claims 塞进 context |
| 3 | `internal/auth/token.go : Parse` | 校验签名、过期时间，还原出 claims |
| 4 | `internal/handler/auth.go : requireAuth` | `context.WithValue` 把身份放进请求的"口袋" |
| 5 | `internal/handler/auth.go : createMenu` | 业务处理，第一句就 `claimsFrom` 把身份掏出来 |
| 6 | `internal/handler/auth.go : claimsFrom` | `ctx.Value` + 类型断言取出 `*auth.Claims` |
| 7 | `internal/service/menu.go : Create` | 用 `claims.Role` 判断是不是超管，然后写库 |

**关键理解**：`requireAuth` 是"包装函数"，它不执行业务，只在调用业务前做检查，检查通过才 `next(w, r)` 放行。这叫**中间件**。

## 四、方法索引（谁定义、谁调用、干什么）

### 入口与配置

| 方法 | 定义位置 | 被谁调用 | 作用 |
|---|---|---|---|
| `main` | `cmd/server/main.go` | 操作系统（程序启动） | 装配依赖、启动 HTTP、等待退出信号 |
| `config.Load` | `internal/config/config.go` | `main`、`migrate` | 读 `.env` + 环境变量，合成 `Config` |
| `loadEnvFile` | 同上（私有） | `Load` | 解析 `KEY=VALUE` 文件，不覆盖已有环境变量 |
| `getEnv` / `getEnvInt` 等 | 同上（私有） | `Load` | 取单个配置项，带默认值 |

### HTTP 层（handler）

| 方法 | 定义位置 | 被谁调用 | 作用 |
|---|---|---|---|
| `NewRouter` | `internal/handler/handler.go` | `main` | 注册所有路由，套上日志和 CORS 中间件 |
| `logRequests` | 同上（私有） | `NewRouter` | 打印每条请求的方法和路径 |
| `health` | 同上 | `GET /healthz` | 存活探针，顺带 Ping 数据库 |
| `info` | 同上 | `GET /api/info` | 返回服务版本、运行时长、数据库版本 |
| `login` | `internal/handler/auth.go` | `POST /api/login` | 处理登录请求 |
| `profile` | 同上 | `GET /api/profile` | 返回当前登录用户信息 |
| `changePassword` | 同上 | `POST /api/password` | 修改密码 |
| `requireAuth` | 同上 | `NewRouter` 中包住需要登录的接口 | 校验 token，通过后把 claims 放进 context |
| `claimsFrom` | 同上（私有） | 各业务 handler | 从 context 取出登录身份 |
| `decodeJSON` | 同上（私有） | 各 POST/PUT handler | 解析请求体，失败自动写 400 |
| `writeAuthError` | 同上（私有） | `login` / `profile` / `changePassword` | 把业务错误翻译成 HTTP 状态码 |
| `createMenu` | `internal/handler/menu.go` | `POST /api/menus` | 新增菜单 |
| `cors` | `internal/handler/cors.go` | `NewRouter` | 跨域中间件 |

### 业务层（service）

| 方法 | 定义位置 | 被谁调用 | 作用 |
|---|---|---|---|
| `NewAuth` | `internal/service/auth.go` | `main` | 创建认证服务，注入用户仓库和 token 签发器 |
| `Login` | 同上 | `handler.login` | 查用户、验密码、签 token、更新登录时间 |
| `Profile` | 同上 | `handler.profile` | 按用户 ID 查资料 |
| `ChangePassword` | 同上 | `handler.changePassword` | 验原密码后更新为新密码 |
| `toProfile` | 同上（私有） | `Login` / `Profile` | 去掉密码哈希，转成对外结构 |

### 数据层（repository）

| 方法 | 定义位置 | 被谁调用 | 作用 |
|---|---|---|---|
| `Open` | `internal/repository/store.go` | `main`、`migrate` | 建连接池并 Ping 校验 |
| `DB` | 同上 | 各 Repository 方法 | 返回底层 `*sql.DB` |
| `Ping` / `Version` / `Close` | 同上 | `handler.health` / `handler.info` / `main` | 探活、查版本、关连接池 |
| `NewUserRepository` | `internal/repository/user.go` | `main` | 创建用户仓库 |
| `ByUsername` | 同上 | `service.Login` | 按用户名查一行 |
| `ByID` | 同上 | `service.Profile` / `ChangePassword` | 按主键查一行 |
| `UpdateLastLogin` | 同上 | `service.Login` | 更新 `last_login_at` |
| `UpdatePassword` | 同上 | `service.ChangePassword` | 更新密码哈希 |
| `scanUser` | 同上（私有） | `ByUsername` / `ByID` | 把 SQL 行扫描成 `User` |
| `List` | 同上 | `service.User.List` | 分页查询用户 |

### 工具包（pkg / auth）

| 方法 | 定义位置 | 被谁调用 | 作用 |
|---|---|---|---|
| `NewManager` | `internal/auth/token.go` | `main` | 创建 JWT 管理器，密钥短于 16 位直接报错 |
| `Issue` | 同上 | `service.Login` | 生成签名后的 token 字符串 |
| `Parse` | 同上 | `handler.requireAuth` | 校验 token，返回 claims |
| `RandomSecret` | 同上 | `main` | 未配 `JWT_SECRET` 时生成临时密钥 |
| `Hash` | `pkg/password/password.go` | `service.ChangePassword`、`migrate` | 明文 → bcrypt 哈希 |
| `Verify` | 同上 | `service.Login`、`ChangePassword` | 比对明文与哈希 |
| `JSON` / `OK` / `Success` / `Error` | `pkg/httpx/response.go` | 所有 handler | 统一输出 `{code, message, data}` |

## 五、推荐阅读顺序

1. [`01-启动装配.md`](01-启动装配.md) —— `cmd/server/main.go` 逐行
2. [`02-配置加载.md`](02-配置加载.md) —— `internal/config/config.go` 逐行
3. [`03-路由与鉴权.md`](03-路由与鉴权.md) —— `handler.go` + `auth.go` 逐行
4. [`04-登录业务.md`](04-登录业务.md) —— `service/auth.go` 逐行
5. [`05-数据访问.md`](05-数据访问.md) —— `store.go` + `user.go` 逐行
6. [`06-工具包.md`](06-工具包.md) —— `token.go` + `password.go` + `response.go` 逐行

读完这条链，项目里其余文件（菜单、角色、用户、AI、资讯）都是同一套套路，换个表换个字段而已。
