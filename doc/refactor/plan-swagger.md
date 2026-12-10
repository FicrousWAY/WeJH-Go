# Phase 6 计划：由代码生成准确的 Swagger 文档

状态：6.1、6.2 全部完成（D-044–D-050）：103/103 接口有文档；UI 只在 app.env 为 dev/test 时挂载于 /api/swagger/*（2026-12-10）。工具已在 D-00x 选定：swaggo/swag v1.16.6 与 gin-swagger v1.6.1，不采用 mygo 原生 Swagger（其响应信封固定为 `code/message/data`）。

## 1. 目标

- 103 个旧版路由各有一个 Swagger 操作，文档内容来自代码注解与 DTO 类型，而不是手工维护的 Apifox 或 `doc/apis/*.md`（后者已过时，仍写着 `errcode/errmsg`）。
- 文档描述的是**保留下来的旧版契约**：HTTP 状态几乎总是 200，业务成败看信封里的 `code`（成功为 1）。
- 文档准确性用**真实响应**检验，而不是"生成成功"本身。

## 2. 约定

| 项 | 约定 |
| --- | --- |
| BasePath | `/api`；`@Router` 写相对路径（如 `/announcement [post]`），不重复前缀 |
| 注解位置 | `app/compat/legacy` 中适配器工厂函数上方；函数结尾的中文行尾注释保留 |
| 响应信封 | `legacy.Envelope{code int, msg string, data any}`；成功用 `@Success 200 {object} legacy.Envelope{data=X}` |
| 业务错误 | 不写 `@Failure 200`（会与 `@Success 200` 冲突）。可能返回的错误码写进操作扩展 `@x-error-codes`（JSON 数组），并在总描述中列出错误码表 |
| 登录 | Cookie 会话（`session` Cookie，Path=/api，7 天）。Swagger 2.0 无法描述 Cookie 认证，因此不定义 securityDefinitions，不标 Bearer/JWT；需要登录或管理员权限的操作在描述中写明，并带 `@x-auth` 扩展（login、admin、foru、stuac） |
| 初始化状态 | 初始化前只开放 `/init/*`，初始化后只开放其余路由；对应操作带 `@x-init-state`（initialized 或 uninitialized） |
| 生成命令 | `go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d ./,./app/compat/legacy -o doc/swagger --outputTypes json,yaml`（6.2 再加 docs.go 与 UI） |

## 3. 准确性检查（Step 6.1 的 Check）

新增工具 `tests/contract/tools/swaggercheck`：

1. 读取生成的 `doc/swagger/swagger.json` 与 harness 的完整报告（`-full-report`；harness 在每个步骤结果中增加请求方法与路径两个字段，仅影响报告）。
2. 对每个响应为 JSON 的步骤找到对应操作（方法 + 路径）：
   - `code == 1`：用文档里的 `data` 模式校验实际 `data` 的类型与字段（文档中没有的字段、类型不符、标为必有却缺失，都算错误）；
   - `code != 1`：该错误码必须出现在操作的 `x-error-codes` 中；
   - 非 JSON 响应（文件下载、重定向）：文档的 `@Produce` 与状态码必须吻合。
3. 已注解操作中没有被任何步骤覆盖的成功模式或错误码，列为"未验证"，不算通过。
4. 每批都跑一次完整门禁，证明注解与 DTO 改动没有改变旧版行为。

## 4. 批次

| 批次 | 内容 |
| --- | --- |
| 6.1-b1 | 基础：总信息、Envelope、错误码表、harness 报告字段、swaggercheck 工具、生成命令（Makefile `swagger`）；注解 system 组 3 个路由验证流程 |
| 6.1-b2 | 用户：注册、登录、信息、绑定、注销等 |
| 6.1-b3 | 功能：课表、教务、图书馆、易校园 |
| 6.1-b4 | 功能：首页定制、失物招领、通知、物资借用、主题 |
| 6.1-b5 | 管理：admin、foru、stuac、初始化 |
| 6.2 | swag 固定版本生成检查（CI 确定性）、gin-swagger UI 与 JSON 访问路径、路由覆盖 100%、Apifox 改为导入生成的规范 |

## 5. 需要负责人决定（6.2 之前）

1. UI 与 JSON 的挂载路径和开放范围。建议只在非生产环境挂在 `/api/swagger/*`（与 Cookie 的 Path=/api 同源，可在浏览器中直接试登录流程），生产不开放。这会新增路由，原本 404 的路径会变成 200。
2. 是否同时加入模板的 `/api/health`。
3. 发布位置（CI 构建产物，或文档站点）。
