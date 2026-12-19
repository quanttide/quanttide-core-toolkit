# Go 服务端核心框架（provider 通用层）

> 规划稿。目标是把各 `src/provider` Go 服务里「每个服务都写一遍、写出来还各不相同」的 HTTP 骨架与持久层样板收进 `packages/go`，让 provider 只留业务。
>
> 定位遵循仓库 README：core 只放机制、不放领域模型、不依赖任何 toolkit；下游按需选包，不强制。本文以 `qtclass-provider` 与 `qtcloud-provider` 为样本，结论对整个 provider 舰队成立。
>
> 命名：持久层一律叫 **Storage**（`storage`），不用 `store`——它是零售领域词，且本组织惯例为 Storage。
>
> 实施状态：P0（契约冻结与模块落地）已完成，代码在 [`packages/go/pkg`](../../packages/go/pkg)，带单测；后续按第 6 节迁移到各 provider。

## 1. 现状：重复证据

在全量 provider（41 个 `src/provider/cmd/server/main.go`）里按文件统计：

| 重复项 | 文件数 | 说明 |
|---|---:|---|
| 定义 `func writeJSON` | 34 | 响应封装各写一份，扁/嵌套错误体两种口径并存 |
| 定义 `func writeError` | 12 | 错误体形状再分叉 |
| `Access-Control-Allow-Origin` | 36 | CORS 头各拼一遍，白名单口径不一 |
| 定义持久层 `interface`（现有 `Store`/`Persister`/`Repository`） | 41 | 存储抽象不复用；新核心统一叫 `Storage` |
| 出现 `ErrNotFound` | 105 | 同一语义各自定义 |
| 定义 `BaseStore[T]` / `CRUDHandler[T]` | 4 | 泛型 CRUD 只在小范围复用 |
| 定义 `func getEnv` | 13 | 环境变量读取各写一份 |
| 定义 `buildRouter/createRouter/newRouter` | 14 | 路由组装各写一份 |
| 出现 `healthz` | 83 | 健康检查各写一份 |
| 依赖 `quanttide-auth-toolkit/.../identity` | 66 | 身份已在收敛，值得照此作为「机制」处理 |

两个样本的具体差异：

- **qtclass-provider**：`cmd/server/main.go` 手写 `buildRouter`；`internal/config` 自带 `getEnv` 与 `AuthBase/CourseBase/LearnBase/CrowdBase` 派生；`internal/middleware/cors.go` 回显 Origin；`internal/handler/content.go` 自写 `writeJSONBytes`；错误体为扁平 `{"error":"<code>"}`；身份直接调 `identity.Client`。
- **qtcloud-provider**：`cmd/server/main.go` 手写 `buildRouter` + 内联 `/healthz`；`internal/handler/response.go` 集中 `writeJSON/writeError/preflight/allowOrigin`，错误体为嵌套 `{"error":{"code","message"}}`；现有存储层（`internal/store`）有接口 + `file`/`oss` 双驱动 + 对象面（`GetObject/PutObjectIfMatch/ListObjects`、`ErrNotFound`/`ErrETagMismatch`）；`internal/auth` 自持 JWT/PAT/租户；`internal/config` 自有 `getEnv`。

结论：HTTP 响应封装、CORS、路由组装、健康检查、环境变量读取、存储接口与双驱动、泛型 CRUD、上游 JSON 客户端，都是**机制而非业务**，正是 core 该收的部分。

## 2. 定位与边界

- **只放机制**：HTTP 骨架、配置读取、持久层抽象与驱动、通用 CRUD、上游客户端、横切中间件。不放 Course / Class / App 等任何领域模型。
- **不依赖任何 toolkit**：core 的 Go 包只依赖标准库；OSS 驱动作为独立子包，只有用它时才引入 SDK。身份语义（JWT/PAT/租户/RBAC）继续归 `quanttide-auth-toolkit`，core 只提供可插拔的「鉴权闸门」接口，由 provider 把 `identity` 适配进来。
- **可选、模块化**：按子包发布，provider 可按需引入 `httpx`、`config`，不引 `storage`。
- **不改变对外契约**：错误体形状（扁平 vs 嵌套）是各服务的对外契约，core 提供两种编码器，由服务选一种，升级不要求改线上响应。

## 3. 包布局

模块路径沿用现有 `packages/go`，子包落在 `pkg/` 下：

```
packages/go/
├── go.mod                         # module github.com/quanttide/quanttide-core-toolkit/packages/go
└── pkg/
    ├── package.go                 # 伞包 quanttide_core（Version）
    ├── config/                    # 环境变量与基址派生
    ├── httpx/                     # 响应/错误体/CORS 预检/ETag 助手
    ├── server/                    # App、路由注册、健康检查、优雅启停
    ├── middleware/                # 通用中间件（CORS、日志、recover）
    ├── storage/                   # Storage 接口 + ErrNotFound/ErrETagMismatch + file 驱动
    ├── storage/oss/               # 阿里云 OSS 驱动（独立子包，按需引 SDK）
    ├── repo/                      # 基于 Storage 的泛型仓储（编解码、ETag、分页）
    ├── crud/                      # 泛型 CRUD handler（合并补丁、校验钩子、错误映射）
    └── upstream/                  # JSON HTTP 客户端（超时/Bearer/错误映射）
```

依赖方向（箭头即 import；core 内部单向，不反向依赖业务）：

```mermaid
flowchart TD
    server["server"] --> httpx["httpx"]
    server --> middleware["middleware"]
    middleware --> httpx
    crud["crud"] --> httpx
    crud --> repo["repo"]
    repo --> storage["storage"]
    storageoss["storage/oss"] --> storage
    upstream["upstream"] --> httpx
    upstream --> config["config"]
    server --> config
```

## 4. 关键契约（草案）

签名只求先把形状定死，后续实现按此收口。

### 4.1 `httpx` —— 响应与错误

```go
// 两种错误体：扁平 {"error":"code"}，嵌套 {"error":{"code","message"}}。
type Envelope int
const (
	Flat   Envelope = iota // {"error":"<code>"}         —— 对齐 qtclass
	Nested                 // {"error":{code,message}}   —— 对齐 qtcloud
)

func WriteJSON(w http.ResponseWriter, status int, v any)
func WriteRaw(w http.ResponseWriter, status int, contentType string, raw []byte)
func WriteError(w http.ResponseWriter, env Envelope, status int, code, message string)

// 通用错误映射接口；identity.ErrorMapper 的方法 Map(error)(int,string,string)
// 可直接作为实现传入，core 不必 import auth toolkit。
type ErrorMapper interface {
	Map(err error) (status int, code, message string)
}
func WriteMapped(w http.ResponseWriter, env Envelope, m ErrorMapper, err error)
```

CORS 与预检收进 `httpx`（或 `middleware`），白名单由构造参数注入，不再各拼头：

```go
type CORS struct {
	AllowedOrigins []string // 精确匹配；localhost/127.0.0.1 默认放行
	AllowHeaders   []string
	Envelope       Envelope // 预检 403 错误体，默认 Flat（qtcloud 用 Nested）
}
func (c CORS) Preflight(w http.ResponseWriter, r *http.Request)
func (c CORS) Middleware(next http.Handler) http.Handler
```

ETag / If-Match 助手（qtcloud 对象面与 qtcloud-course 已在用）：

```go
func IfMatchOK(r *http.Request, etag string) bool
func WritePreconditionFailed(w http.ResponseWriter, env Envelope)
```

### 4.2 `config` —— 环境变量与基址

```go
type Env struct{ /* 变量查找可注入，便于测试 */ }
func OS() Env
func (e Env) String(key, fallback string) string
func (e Env) Required(key string) (string, error)
func (e Env) Bool(key string, fallback bool) bool
func (e Env) Int(key string, fallback int) int
func (e Env) Duration(key string, fallback time.Duration) time.Duration

// 网关基址派生：<base>/qtcloud-auth、<base>/qtcloud-learn ……
func Join(base, path string) string                 // 去尾斜杠再拼
func (e Env) BaseURL(key, fallback string) string
```

取代 `internal/config` 里的 `getEnv` 与手写 `strings.TrimRight(base, "/")+"/qtcloud-x"`；业务基址常量仍留在各服务 config。

### 4.3 `server` —— 路由注册、健康检查、启停

```go
// 沿用现有 handler.Register(mux) 习惯，抽成接口。
type Registrar interface { Register(*http.ServeMux) }

type App struct {
	Mux *http.ServeMux
	// 超时、日志等由 Option 注入
}
func New(opts ...Option) *App
func (a *App) Handle(pattern string, h http.HandlerFunc) // 透传 net/http 1.22 模式路由
func (a *App) Mount(regs ...Registrar)
func (a *App) Healthz(detail func() map[string]any) // 默认回 {"status":"ok"}
func (a *App) Run(ctx context.Context, addr string) error // 优雅停机 + 读写超时
```

这样 `main.go` 只剩：读配置 → 建依赖 → `app.Mount(...)` → `app.Run`，不再各自 `http.ListenAndServe`。

### 4.4 `storage` —— 集合面 + 对象面 + file 驱动

直接复刻 qtcloud 已验证的接口（全舰队最成熟的一块），补内建 `file` 驱动；OSS 驱动拆到 `storage/oss`：

```go
var ErrNotFound = errors.New("storage: not found")
var ErrETagMismatch = errors.New("storage: etag mismatch")

type Storage interface {
	// 集合面：键 = <collection>/<id>.json
	List(collection string) ([]byte, error)
	Get(collection, id string) ([]byte, error)
	Create(collection string, data []byte) (id string, err error)
	Update(collection, id string, data []byte) error
	Put(collection, id string, data []byte) error
	Delete(collection, id string) error
	// 对象面：键即对象键
	GetObject(key string) ([]byte, error)
	StatObject(key string) (Object, error)
	PutObject(key string, data []byte) error
	PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error)
	DeleteObject(key string) error
	DeletePrefix(prefix string) error
	ListObjects(prefix, delimiter string) (Listing, error)
	Close() error
}

type Config struct {
	Driver string // "file" | "oss"
	Path   string // file: 目录；oss: 桶名
	Endpoint, AccessKeyID, AccessKeySecret string // 仅 oss
}
func New(cfg Config) (Storage, error) // 工厂，按 Driver 选驱动
```

- `file` 驱动只依赖标准库，先进 `storage`。
- `storage/oss` 单独放 `aliyun-oss-go-sdk`，不用 OSS 的服务不编译、不引它（避免给纯本地服务加第三方依赖）。

### 4.5 `repo` —— 泛型仓储（可选的第二层）

给 `qtcloud-course` / `qtcloud-learn` 的 `BaseStore[T]` 一个统一种子，把「JSON 编解码 + 集合读写」沉下来（ETag 走 `storage` 对象面）：

```go
// Storage 是 Collection 所需的最小集合存储接口；storage.Storage 满足它，
// 服务也可用自己的持久化适配器（保留旧快照格式）。
type Storage interface {
	List(collection string) ([]byte, error)
	Get(collection, id string) ([]byte, error)
	Put(collection, id string, data []byte) error
	Delete(collection, id string) error
}

type Collection[T any] struct{ /* Storage + 集合名 */ }
func NewCollection[T any](st Storage, name string) *Collection[T]
func (c *Collection[T]) List() ([]*T, error)
func (c *Collection[T]) Get(id string) (*T, error)   // ErrNotFound 原样上抛
func (c *Collection[T]) Create(v *T) (*T, error)
func (c *Collection[T]) Put(id string, v *T) error
func (c *Collection[T]) Delete(id string) error
```

内存版（原 `BaseStore`）保留在 `repo/memory`，供无持久化需求的测试与示例使用。

### 4.6 `crud` —— 泛型 CRUD handler

把 `qtcloud-learn` 的 `CRUDHandler[T]` 与 `qtcloud-course` 的合并补丁语义收敛为一处。仓储用接口做缝，provider 可接 `repo.Collection`、`repo/memory` 或自有实现：

```go
type Repository[T any] interface {
	List() ([]*T, error)
	Get(id string) (*T, error)
	Create(v *T) (*T, error)
	Update(id string, v *T) (*T, error)
	Delete(id string) error
}

type Options[T any] struct {
	MergePatch bool                        // PUT 按合并语义，仅覆盖出现字段
	Validate   func(*T) error              // 业务校验；返回错误即 400
	Envelope   httpx.Envelope
	Mapper     httpx.ErrorMapper           // 设置后所有错误（含校验/解码）都交给它映射
	ETag       func() string               // 可选：响应带 ETag，Update 校验 If-Match
}

// Mapper 可用 errors.As / errors.Is 识别这些类型与哨兵：
// *ValidationError、ErrInvalidBody、ErrPreconditionFailed、storage.ErrNotFound
type ValidationError struct{ Msg string }

type Handler[T any] struct{ /* ... */ }
func NewHandler[T any](repo Repository[T], opts Options[T]) *Handler[T]
func (h *Handler[T]) Register(mux *http.ServeMux, base string) // 注册 GET/POST/GET{id}/PUT{id}/DELETE{id}
```

### 4.7 `upstream` —— JSON HTTP 客户端

给 `qtclass` 的 `learn` / `pay` 客户端与 `qtcloud` 的 `workprovider` 客户端一个公共骨架（超时、Bearer 注入、错误映射）：

```go
type TokenSource func(ctx context.Context) (string, error) // 动态令牌（如服务 JWT）

type Config struct {
	BaseURL     string        // 可选；为空不发
	Token       string        // 静态令牌；TokenSource 优先，取空时回退
	TokenHeader string        // 静态令牌头，默认 Authorization；动态令牌固定走 Authorization
	TokenSource TokenSource   // 动态令牌以 Authorization: Bearer 发送
	Timeout     time.Duration // 默认 5s（未给 HTTP 时）
	HTTP        *http.Client  // 可选；流式响应可不设超时
}
type Request struct {
	Method  string
	Path    string
	Query   url.Values
	Body    any
	RawBody []byte // 原始请求体（优先于 Body）
	Header  http.Header
}
type Client struct{ /* ... */ }
func New(cfg Config) *Client
func (c *Client) DoRaw(ctx context.Context, req Request) (*http.Response, error) // 流式/原始响应
func (c *Client) DoJSON(ctx context.Context, req Request, out any) error
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error
func (c *Client) GetJSON(ctx context.Context, path string, out any) error
func (c *Client) PostJSON(ctx context.Context, path string, body, out any) error

// 上游失败保留状态码、错误码与响应体，交 handler 决定映射成 404/409/502/503。
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Body       []byte
}
func (e *APIError) Error() string
```

## 5. 两样本映射

| 现有位置 | 现状职责 | 收进 core |
|---|---|---|
| qtclass `internal/handler/content.go` `writeJSONBytes` | 响应封装 | `httpx.WriteRaw` / `WriteJSON` |
| qtclass `internal/middleware/cors.go` | CORS 回显 | `httpx.CORS` / `middleware` |
| qtclass `internal/config` `getEnv`、`AuthBase`… | 环境变量 + 基址派生 | `config.Env` + `config.Join` |
| qtclass `cmd/server/main.go` `buildRouter` | 路由组装 | `server.App.Handle/Mount` |
| qtclass `internal/learn/client.go`、`internal/pay/client.go` | 上游 JSON 客户端 | `upstream.Client` |
| qtcloud `internal/handler/response.go` | `writeJSON/writeError/preflight/allowOrigin` | `httpx` |
| qtcloud 存储层（`internal/store`） | Storage + `file`/`oss` + 对象面 | `storage` + `storage/oss` |
| qtcloud `internal/config` `getEnv` + `store.Config` | 配置 | `config.Env` + `storage.Config` |
| qtcloud `cmd/server/main.go` `buildRouter` + `/healthz` | 路由/健康检查 | `server.App.Mount/Healthz` |
| qtcloud `internal/workprovider/client.go` | 上游客户端 | `upstream.Client` |
| qtcloud-course `internal/store/base.go` `BaseStore[T]` | 泛型仓储 | `repo.Collection` / `repo/memory` |
| qtcloud-learn `internal/handler/crud.go` `CRUDHandler[T]` | 泛型 CRUD | `crud.Handler` |

不在收口范围：`internal/content`（qtclass 的内容聚合）、`internal/auth`（qtcloud 的身份/租户）、各 `internal/domain`——这些是业务或身份语义。

## 6. 迁移路径

小步、可回退；每步都以 `go build ./... && go vet ./... && go test ./...` 收口。core 未发布前用 `replace` 指向本仓本地路径，发布后改版本号。

**P0｜冻结契约（本稿）**
定包名（`storage` 不用 `store`）、接口与错误语义；为每个子包建空目录与 README/CHANGELOG 占位；沿用既有 `verify-go.yml` 的 `go build/vet/test` 门禁。

**P1｜`httpx` + `config` + `server` 先落 qtcloud**
qtcloud 的 `internal/handler/response.go`、`internal/config`、`cmd/server/main.go` 已有集中封装，改动面最小。把 `writeJSON/writeError/preflight/allowOrigin` 换成 `httpx`（保留 `Nested` 错误体），`getEnv` 换 `config.Env`，`buildRouter` 收进 `server.App`。验收：线上响应形状不变，`go test ./...` 全绿。

**P2｜`storage` 抽取，qtcloud 先迁 `file` 驱动**
把 `internal/store` 的接口、`ErrNotFound/ErrETagMismatch`、对象面搬进 `storage`，`file` 驱动进 `storage`；`oss` 驱动进 `storage/oss`。qtcloud 切到 `storage.New(cfg)`，删除本地 `internal/store` 副本。

**P3｜qtclass 落地**
`content.Source` 不动（属业务）；只换 `httpx`（用 `Flat` 错误体）、`middleware`→`httpx.CORS`、`config`、`server.App`。验收：`/content`、`/courses`、`/me`、`/enroll*` 行为与错误码不变。

**P4｜`repo` + `crud` 落 qtcloud-course / qtcloud-learn**
两者已分别有 `BaseStore[T]` 与 `CRUDHandler[T]`，先把 `CRUDHandler` 换成 `crud.Handler`，再把 `BaseStore` 收敛为 `repo.Collection`（无持久化需求处用 `repo/memory`）。这一步涉及泛型仓储语义，单独提测。

**P5｜`upstream` 收敛客户端**
qtclass `learn`/`pay`、qtcloud `workprovider` 换成 `upstream.Client`；provider 侧只保留 DTO 与错误映射表。

**P6｜全舰队推广**
按同一映射逐仓替换，删掉各 provider 里的 `writeJSON/getEnv/CORS/buildRouter/healthz` 本地副本；保留各服务自定义的错误码文案（见风险）。

## 7. 非目标

- **不做领域模型**：Course / Class / Enrollment / App / Tenant 等一律留领域 toolkit 与各 provider，core 不碰。
- **不接管身份语义**：JWT/PAT/租户/RBAC/服务账号仍归 `quanttide-auth-toolkit`。core 的「鉴权闸门」只是一个 `func(*http.Request) (Principal, error)` 适配缝。
- **不引数据库/ORM**：只到对象存储与文件，不铺 SQL 层。
- **不统一网关前缀与 API 版本**：`/api`、资源直挂等由各服务与网关自行决定。

## 8. 风险与开放问题

- **core 不依赖 toolkit，但身份必须桥接**：qtcloud 的 `Auth`（管理口令/JWT/PAT/租户）与 qtclass 的 `identity.Client` 语义都在 auth toolkit。core 只提供适配接口（如 `type Authenticator interface{ Authenticate(*http.Request) (Principal, error) }`），由各 provider 注入；core 绝不 import `quanttide-auth-toolkit`。
- **OSS SDK 版本不一致**：qtclass 用 `aliyun-oss-go-sdk v2.2.9`，qtcloud 用 `v3.0.2`。收进 `storage/oss` 需先统一版本，建议以 qtcloud 的 v3 为准并在迁移 P2 一次性对齐。
- **Go 版本基线**：两个样本都声明 `go 1.26.4`，并已用 `net/http` 1.22 模式路由（`GET /x`）。core 可声明 `go 1.26`；舰队里仍有 `go 1.18/1.22/1.23` 的包/示例，那些要引 core 需先升。
- **错误体两口径**：`Flat` 与 `Nested` 都是对外契约，迁移期不动形状；由各服务选其一，不能由 core 强制统一。
- **错误码文案**：qtclass CONTRIBUTING 已规定固定英文串口径。core 只给结构与默认 `ErrorMapper`，文案由各服务注入，避免把文案统一成一家。
- **健康检查 detail**：qtcloud 回 `{"status":"ok","driver":"..."}`，qtclass 回 `ok\n`。`server.App.Healthz` 支持 `detail` 注入，保持各自形状。
- **命名同步**：本次只在 core 用 `storage`；qtcloud 现有 `internal/store` 在 P2 迁移时一并改名，避免两套词并存。

## 9. 验收

- 新 provider「零到第一个端点」的样板行数显著下降：`main.go` 目标 < 40 行，无自写 `writeJSON/getEnv/CORS/healthz`。
- 迁移完成后删除各 provider 的本地副本，`go build ./... && go vet ./... && go test ./...` 全绿，线上响应与错误码不变。
- core 每个子包有 table-driven 单测；纯 `file` 驱动服务不新增第三方依赖。
- 文档：按仓库 README 为 `packages/go` 及其子包补 README/CHANGELOG，版本号由人定，AI 不自行决定号段。
