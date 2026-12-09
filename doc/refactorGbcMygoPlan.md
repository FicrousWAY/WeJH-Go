# WeJH-Go 使用 gbc / mygo 的兼容重构方案

## Primary goal：主要目标

现有前端和调用方无需修改，即可继续使用全部原有接口，得到与旧后端一致的结果和业务副作用；后端通过人工编写、审核的 SQL 管理表结构，通过 GORM Gen 生成数据访问代码，并从代码自动产出接口文档。

本文件是修改建议和实施步骤，本轮没有执行重构、连接数据库或运行迁移。分析基于当前工作区提交 `5e35679`，外部工具源码核对日期为 2026-10-29；上线数据库结构和历史请求样本仍需在实施阶段采集。

## 补充执行要求（2026-10-29）

后续执行以 [Claude Code 英文执行文档](/Users/ficrousway/GitHub/WeJH-Go/doc/claudeCodeRefactor.en.md) 为准；以下要求优先于本文件中不再适用的迁移建议。

1. 所有旧 HTTP 接口最终都包装为兼容层：旧路径/参数/鉴权 → 旧协议适配器 → 新业务接口 → 新服务/仓储 → GORM Gen；结果和错误经适配器转回旧协议。新业务接口默认是进程内接口，不额外创建公网 v2 路由，不通过自 HTTP 请求连接新旧实现。
2. 兼容层只处理旧协议、会话、权限及映射，不保留第二套业务逻辑。迁移中的旧 service 桥接须逐条记录并最终移除，不能把“新结构包住旧 handler”当作完成重构。
3. 每个可独立执行的步骤（包括模块中的各次变更）结束后，运行与冻结旧版的等价校验及累计回归；失败先修复并重跑，不进入依赖它的下一步。缺少环境、样本或验证条件时标记 BLOCKED/NOT RUN，不能宣称一致。
4. 执行时持续更新修改日志、进度和验证证据；记录修改原因、文件/函数、接口、命令及退出码、旧新差异、修复和回滚方式。英文执行文档中提供日志模板。
5. 项目内每个 Go 函数、方法（包括测试及生成函数）结束后添加简短中文用途注释；生成代码通过生成器模板或确定性的 AST 后处理添加，禁止手改生成物。执行文档规定了闭包和语法边界的处理方式。

最终结构以英文执行文档中的兼容层布局为准；本文件后文的原目录建议是迁移前参考。

## 建议先确定的技术决策

| 项目 | 建议 | 原因 |
| --- | --- | --- |
| gbc | 作为脚手架和开发工具，在隔离目录生成参考工程 | 它不是运行时框架，不能在当前仓库直接套模板覆盖 |
| mygo | 使用 `github.com/zjutjh/mygo`，逐项引入配置、日志、连接等组件 | 它仍基于 Gin，可逐步迁移；不是同名桌面框架 |
| HTTP 协议 | 自建兼容回复层，沿用旧鉴权和路由行为 | mygo 默认 `message`、成功码 200；旧后端是 `msg`、成功码 1 |
| 数据库 | SQL 是表结构的唯一依据；应用启动只连接、检查版本 | 手工建表不等于没有迁移历史，后续 ALTER TABLE 同样需编号管理 |
| GORM Gen | 从应用过 SQL 的专用开发库生成 model/query，生成物提交 Git | 不从生产库动态生成，也不手改生成物 |
| Swagger | 本轮优先选 `swaggo/swag` + `gin-swagger`，显式描述旧 DTO | 无需修改 mygo 的默认文档封装；代码注释和 DTO 随接口一起审核 |
| 原生 mygo Swagger | 可选替代方案，先完成文档兼容适配再使用 | 它能自动发现路由，但预设了另一套响应结构，不能直接反映旧协议 |
| 发布方式 | 按模块替换，一个接口在同一实例中只注册一次 | 每一步都能对照旧后端验收，失败可回滚应用 |

这里“自动文档”指从代码和元数据生成规范文件、展示和发布，不代表生成器能推断所有权限、业务分支和错误码。仍需维护代码旁的描述和兼容性测试，但不再维护第二份 Apifox 接口定义。

## Phase 0：文档与工具链核验

**如何服务主要目标：** 先确认工具的真实能力和默认行为，避免重构过程中无意更换对外协议或数据库语义。

### 已确认的现状

| 范围 | 当前代码证据 | 重构约束 |
| --- | --- | --- |
| 路由 | [router.go](/Users/ficrousway/GitHub/WeJH-Go/config/router/router.go:9) 及相邻五个路由文件；静态检索得到 103 处方法注册 | `/api` 前缀、方法、路径、初始化状态门禁全部保留；最终以 Gin 实际注册结果核准 |
| 回复 | [jsonResponse.go](/Users/ficrousway/GitHub/WeJH-Go/app/utils/jsonResponse.go:10)、[codes.go](/Users/ficrousway/GitHub/WeJH-Go/app/utils/stateCode/codes.go:3) | `{code,msg,data}`；成功 `1/OK`；常见业务错误 HTTP 200、data 为 null，不能一律改为 4xx/5xx |
| 异常 | [apiException.go](/Users/ficrousway/GitHub/WeJH-Go/app/apiException/apiException.go:19)、[errHandler.go](/Users/ficrousway/GitHub/WeJH-Go/app/midwares/errHandler.go:15) | 存在新旧两套错误码定义，须逐接口采样，不能仅按错误名称重新编号 |
| 登录 | [session user.go](/Users/ficrousway/GitHub/WeJH-Go/app/services/sessionServices/user.go:12)、[session config.go](/Users/ficrousway/GitHub/WeJH-Go/config/session/config.go:16) | 默认 Cookie 名 wejh-session，实际配置优先；Path=/api，7 天，会话 key 是 id，当前取值断言 int |
| 权限 | [midwares](/Users/ficrousway/GitHub/WeJH-Go/app/midwares/checkAdmin.go:12)、[UserType](/Users/ficrousway/GitHub/WeJH-Go/app/models/user.go:23) | 普通登录、Admin、ForU、StudentAffairsCenter 的放行范围不同；不能合成一个通用管理员校验 |
| 数据库 | [database.go](/Users/ficrousway/GitHub/WeJH-Go/config/database/database.go:14)、[migrations.go](/Users/ficrousway/GitHub/WeJH-Go/config/database/migrations.go:9) | 启动调用 AutoMigrate，登记了 18 个模型；实际表结构必须从部署数据库核对 |
| 数据与 DTO 混用 | [announcement.go](/Users/ficrousway/GitHub/WeJH-Go/app/models/announcement.go:5)、[lowBatteryAlertSubscription.go](/Users/ficrousway/GitHub/WeJH-Go/app/models/lowBatteryAlertSubscription.go:3) | 字段含 publishTime / publish_time、ID / id、threshhold；保留接口拼写，通过映射隔离生成模型 |
| 软删除与空值 | [supplies.go](/Users/ficrousway/GitHub/WeJH-Go/app/models/supplies.go:5)、[borrowRecord.go](/Users/ficrousway/GitHub/WeJH-Go/app/models/borrowRecord.go:5) | gorm.DeletedAt、Unscoped 查询和 nullable 借还时间必须保留 |
| 第三方与缓存 | app/services/{funnelServices,yxyServices,userCenterServices}、app/config/config.go、app/utils/circuitBreaker | 保留超时、缓存 key/TTL、加解密、失败映射、探活及降级行为 |
| 已有文档 | [user-api.md](/Users/ficrousway/GitHub/WeJH-Go/doc/apis/user-api.md:10) 还描述旧 /api/code/weapp | 现有手写文档不能作为唯一兼容基线，以运行代码和实际样本为准 |
| 验证基础 | [.github/workflows/go.yml](/Users/ficrousway/GitHub/WeJH-Go/.github/workflows/go.yml:1) 构建并运行 go test；当前未检索到 *_test.go | 需要新增行为基线，现有 CI 通过不能证明接口兼容 |

尤其注意：密码登录、Session 登录、微信登录的返回字段并不完全相同。见 [auth.go](/Users/ficrousway/GitHub/WeJH-Go/app/controllers/userController/auth.go:57)，不能为了抽取公共 DTO 自动给所有登录方式补齐字段。

### Allowed APIs：已核实可用接口

- gbc：`gbc new {app} [path]`、`gbc api <key>`，参数种类开关包括 `--body`、`--query`、`--header`、`--uri`；`gbc codegen` 用于状态码注册，不负责 ORM 或 Swagger。依据：[gbc 官方仓库](https://github.com/zjutjh/gbc)、`cmd` 中的命令实现。
- 模板：GORM Gen 入口为 `go run ./cmd/gen`，配置在 `cmd/gen/generate.go`；参考 [gbc-template](https://github.com/zjutjh/gbc-template)。采用该目录布局时复用此命令，定制生成配置。
- GORM Gen：`gen.NewGenerator`、`UseDB`、`GenerateModel`、`GenerateModelAs`、`ApplyBasic`、`Execute`；参考 [Database To Structs](https://gorm.io/gen/database_to_structs.html)、[DAO Overview](https://gorm.io/gen/dao.html)。
- mygo 连接：`ndb.New` 建立连接与连接池；不需要通过它执行 AutoMigrate。连接取得后可用生成的 `query.Use(db)` 组装查询层，参考 [ndb 源码](https://github.com/zjutjh/mygo/tree/main/ndb)。
- mygo 文档：`swagger.CM` 是 handler 名到元数据的 map；`swagger.DocumentHandler(engine *gin.Engine) gin.HandlerFunc` 从已登记的 handler 生成规范。模板在 dev/test 注册 `/api/swagger.json`，默认 JSON，`?format=yaml` 输出 YAML。参考 [swagger 源码](https://github.com/zjutjh/mygo/tree/main/swagger)、[模板路由](https://github.com/zjutjh/gbc-template/blob/main/register/route.go)。
- 推荐文档路线：`swag init -g main.go -o docs`，入口迁移后相应改 `-g`；Gin 使用 `ginSwagger.WrapHandler(swaggerFiles.Handler)`。依据：[swag README](https://github.com/swaggo/swag)、[gin-swagger 用例](https://github.com/swaggo/gin-swagger)。

### 默认行为差异

1. [mygo reply](https://github.com/zjutjh/mygo/blob/main/foundation/reply/reply.go) 使用 code/message/data，不能直接替代旧 JsonResponse。
2. [mygo api_stand.go](https://github.com/zjutjh/mygo/blob/main/swagger/api_stand.go) 预设 code/message/data；只替换业务 DTO 标签不能修正文档外层。
3. [mygo session](https://github.com/zjutjh/mygo/tree/main/session) 身份 key 与当前 id 不同，Cookie Path 默认也不同。先沿用当前 gin-contrib/sessions；如后期迁移，另做存量 Cookie、Redis 编码和续期兼容测试。memory store 的跨进程延续另行评估，不能承诺重启后会话保留。
4. [模板生成配置](https://github.com/zjutjh/gbc-template/blob/main/cmd/gen/generate.go) 的 deleted_at 示例采用毫秒软删除类型，并有 tinyint 类型映射。旧 Supplies 使用时间型 gorm.DeletedAt，不能照搬；tinyint 也不能全局改成 bool 或 int8。
5. 当前项目 Go 1.22.9、Gin 1.10、GORM 1.25.12；核对的 mygo main 声明 Go 1.24.7、Gin 1.11、GORM 1.31。选定并锁住具体提交，先独立验证依赖升级，不能在原 Go 1.22 CI 上直接套最新模板。参考 [mygo go.mod](https://github.com/zjutjh/mygo/blob/main/go.mod)。

本次读取的源码快照：gbc `7a54e3d9ee08fa9e2b6c8b9eb554b65ac41d0129`，mygo `dcf0370990a8104af063f0a9a367b74c675264be`，gbc-template `7c5ff371b99f98ed2581d8b2043fcfb0a307e9ca`。模板声明 mygo v1.6.11、Gen v0.3.26；这是版本选型的核验起点，不能将 main 快照和 tag 当作同一个版本。当前 Gen 独立 gentool 的工具链要求也可能高于旧项目，建议采用模板式 Go 生成程序并锁定依赖，参见 [Gen Tool](https://gorm.io/gen/gen_tool.html)。

**本阶段验收：** 记录 gbc、mygo、模板、Gen、swag 的固定版本/提交及 Go 版本；阅读上述实现并列出适配项。不得凭空使用 `gbc swagger`、`gbc gen model` 等未验证命令。

## Phase 1：冻结接口和业务行为基线

**如何服务主要目标：** 把“完全一致”变成可执行的检查，重构后能比较返回结果、数据变化和外部调用。

**实施内容：**

1. 从当前 `config/router/*.go` 和 Gin `Routes()` 导出 method/path/handler 清单；另记录路由分组和中间件顺序，因为 Routes() 不包含完整权限规则。
2. 为每条接口记录 query/body/form/multipart、字段名、必填/可选、缺失和零值处理、JSON 类型、HTTP 状态、业务码和文本、Cookie/Header、权限、初始化状态。
3. 在独立测试环境采集成功和失败样本，建立 contract/golden tests：解析 JSON 比较键、值和类型，区分字段缺失、null、[]、空字符串、零时间。只归一化明确允许变化的时间、随机文件名、会话值，不能忽略整个 data。
4. 建立身份与系统状态矩阵：未初始化/已初始化 × 未登录/普通用户/ForU/学生事务中心/Admin。保留当前检查顺序决定的首个错误，以及未知路径/方法和尾斜杠行为。
5. 写接口在两份相同的数据库、Redis、文件夹副本上顺序回放，比较变更和第三方调用参数。微信、用户中心、funnel、易校园用固定响应替身，不能将写请求同时打到同一真实环境。
6. 留下旧二进制、配置快照和脱敏数据夹具，供后续每阶段对照。

**复制参考：** 路由从现有 `config/router` 原样提取；响应从 `app/utils/jsonResponse.go`、错误处理从 `app/apiException` 和 `app/midwares/errHandler.go` 提取；业务断言以各 controller/service 为依据，而非旧 Markdown。

**验收：** 路由清单覆盖当前所有注册接口；每条接口至少有正常场景与其适用的参数/权限/业务失败场景；关键写流程验证数据库、Redis、文件副作用。未知或不可重现行为单独登记，解决后再迁移对应接口。

**约束：** 本轮不顺便统一命名、错误码、HTTP 状态、排序、默认分页或校验规则；发现旧问题先登记，修复另行变更。

## Phase 2：建立 SQL 基线，解除启动迁移

**如何服务主要目标：** 新旧应用继续访问同一套表和数据，同时让表结构变更能够提前审核和复现。

**实施内容：**

1. 对部署库的脱敏副本核查 `SHOW CREATE TABLE` 和 information_schema，整理 18 个模型对应的真实表；记录额外表的归属，不凭模型数量推断数据库只有 18 张表。
2. 核对列类型/有无 unsigned、长度、主键、自增、索引、NULL、默认值、字符集/排序规则、引擎、时间精度、时区及现有外键。首次迁移保留结构，不新增业务唯一约束或级联删除。
3. 新增 `deploy/sql/migrations/000001_baseline.up.sql`，人工审核建表语句；后续修改以新的编号 SQL 增量追加，不修改已发布文件。运行器元数据表不纳入业务代码生成。
4. 新环境按顺序执行 SQL。存量环境核验 schema 与 baseline 一致后，通过所选运行器的 baseline/版本登记机制接管，不能重新执行 CREATE TABLE；有差异则写明确的校正 SQL 后再登记。
5. 数据库连接初始化中删除 `autoMigrate(db)` 调用及 `config/database/migrations.go` 的迁移实现。mygo 数据库初始化也只负责连接、Ping、连接池和版本兼容检查。
6. 应用启动校验支持的 schema 版本和必要列，版本不兼容时给出明确错误；DDL 在发布作业中单独执行，运行时账户无须 CREATE/ALTER/DROP 权限。
7. 保留 `configs` 数据及 Redis 中初始化标记、加密密钥等业务状态，不把“建好表”视为已完成 `/api/init` 业务初始化。不要额外种入会改变旧行为的数据。

**执行流程：** 人工写 SQL → 审核 → 专用开发库应用 → 生成代码 → 测试 → 发布前应用兼容的增量 SQL → 发布应用。可以采用固定版本的迁移执行器管理顺序/校验和；它只执行人写的 SQL，不恢复 AutoMigrate。

**复制参考：** 用现有连接 DSN、时区和配置作为语义基线，参见 `config/database/database.go:21` 与 `main.go:28`；表定义从实际 SHOW CREATE TABLE 整理，禁止从模板示例 DDL 推断业务表。

**验收：** 空库能用 SQL 构建；存量副本接管不丢数据；启动不产生 DDL；SQL 重放后的 schema 与基线一致；查询 `AutoMigrate` 和 `Migrator().CreateTable` 等确认没有替代的启动建表入口。

**约束：** MySQL DDL 不能假定像普通业务事务一样完整回滚；上线前演练备份恢复，首轮保持数据库结构兼容旧程序，应用回滚不自动执行 DROP TABLE。

## Phase 3：从数据库生成 model/query，分离接口 DTO

**如何服务主要目标：** 数据访问改用生成代码，同时确保数据库字段类型和 Go 结构变化不会改变接口输出。

**建议目录：** 尽量沿用 gbc 模板已有职责划分，减少无关搬迁。

```text
cmd/server/                 # 依赖初始化、服务启动与优雅退出
cmd/gen/                    # 专用 GORM Gen 程序，不启动完整应用
register/                   # 路由和依赖装配
app/controllers/            # 绑定请求、调用 service、返回兼容协议
app/dto/                    # 手写请求/响应类型，保留原 json/form/binding 标签
app/services/               # 业务规则，逐步减少 Gin 和全局依赖
app/repositories/           # 手写查询编排，调用生成 query
app/models/                 # 迁移期间保留；结束后只留必要业务类型/兼容别名
dao/model/                  # Gen 生成的持久化结构，不作为接口 DTO
dao/query/                  # Gen 生成的类型安全查询，不手改
deploy/sql/migrations/      # 人工编写的版本化 SQL
docs/                      # Swagger 生成物
tests/contract/             # 接口与业务副作用对照用例
```

**实施内容：**

1. 复制模板 `cmd/gen/generate.go` 的 Generator 生命周期，替换连接和映射策略。生成器直接读取专用开发库 DSN，不导入会在 init() 读取业务配置并退出的现有 `config/config`。
2. 明确业务表白名单及模型名，避免无条件 GenerateAllTable 把迁移工具或其他业务的表带入。先从 announcements 做试点，真实表名需先核对。
3. 使用 Gen 的 FieldType/FieldRename/GenerateModelAs 等固定 Go 类型映射；核对 int/uint、UserType、SchoolBusType、bool、nullable 时间、默认值和 gorm.DeletedAt。不要照抄模板的毫秒软删除和通用 tinyint 规则。
4. 请求、响应 DTO 复制旧标签；通过 mapper 转换 model → DTO，包括 NULL 映射成旧零值还是 null、nil slice 是否保留。旧模型里不落库的 ThemeConfig、FormatTheme、OldInfo 等不应变成表。
5. 仓储逐项替换数据库调用：First/Find 的未找到行为、Updates 是否忽略零值、Save/upsert、默认值、Limit/Offset、Unscoped、SQL 表达式、事务边界均逐项对照。尤其旧 struct Where 忽略零值，不能直接改为无条件 Eq(0)/Eq("")。
6. 主题删除原有事务必须保留，事务中全部使用 tx 绑定的查询对象；不能回落全局 query。库存 SQL 运算保留原语义；为旧流程增加事务或锁属于行为变化，应另做方案。
7. 生成物提交 Git；用相同 SQL、数据库版本、生成配置和依赖版本重生成，要求无差异。生成模型在内部可以使用新类型，但存量 Session 的 id 仍需按旧 int 读写。

**Gen 最小示例（展示试点配置，不代表完整生成器）：**

```go
g := gen.NewGenerator(gen.Config{
	OutPath:      "./dao/query",
	ModelPkgPath: "./dao/model",
	Mode:         gen.WithDefaultQuery | gen.WithQueryInterface,
	FieldNullable: true,
	FieldSignable: true,
})
g.UseDB(db) // 独立连接到由已审核 SQL 建好的开发库
g.ApplyBasic(g.GenerateModel("announcements", gen.FieldType("id", "int")))
g.Execute()
```

从项目根目录执行 `go run ./cmd/gen`。示例省略连接和错误处理；完整实现要校验 DSN、处理连接失败、显式配置全部业务表。`FieldNullable: true` 是内部建模选择，外部响应必须经 DTO 转换保持旧结果。

**复制参考：** [Gen 官方配置](https://gorm.io/gen/dao.html)、[字段选项](https://gorm.io/gen/database_to_structs.html)、[软删除](https://gorm.io/gen/delete.html)、[事务](https://gorm.io/gen/transaction.html)；项目的 `app/services/themeServices/themeService.go:92`、`app/services/suppliesServices/suppliesService.go` 是重点行为基线。

**验收：** announcements 试点生成可编译，接口快照不变；软删除后普通查询隐藏、管理查询可见、永久删除语义不变；false/0/空字符串和 NULL 更新测试通过；主题事务故障可回滚；生成两次无额外差异。

**约束：** 不手改生成文件，不在生成时建表，不把生成 model 直接输出为 JSON，不为了迁移一次性重写全部 SQL。

## Phase 4：接入 gbc / mygo，按模块替换实现

**如何服务主要目标：** 获得新工程组织和可复用基础组件，同时保留每个接口的旧契约。

**操作步骤：**

1. 将 Go 工具链升级作为独立变更验证，并同步 CI、构建镜像、生产构建环境。锁定 gbc、mygo、Gen、swag 版本，不让自动升级混入业务迁移。
2. 配置好 `GBC_VERSION` 为核验过的 tag 或 commit 后，执行 `go install github.com/zjutjh/gbc@"$GBC_VERSION"`，再查看 `gbc --help`。在独立参考目录执行 `gbc new wejhRefactor /private/tmp`，确认最终路径，不能针对当前非空仓库执行覆盖生成。
3. 注意当前 gbc new 会通过 SSH 拉取模板，并执行 mygo 的 latest 升级；仅用于参考工程，生成后立即审查和固定依赖。它不是可复现依赖锁定流程；实施可固定模板提交后只选取所需文件。
4. 提取启动、register、api/service、dao 分工；保持现有模块名 `wejh-go` 与目录命名风格，无需为使用 gbc 先改全部包名。
5. 保留 Gin Engine，让旧 handler 与已迁移 handler 在不同路由共存。路由前缀仅拼接一次，每条 method/path 只登记一次；用路由清单做比较。
6. 提取兼容 Response/ErrHandler：沿用 code/msg/data、成功码 1、错误码文本和 HTTP 状态。不要直接用模板 Success 回复，也不要把旧错误转换成框架默认错误。
7. 第一轮保留现有 Cookie Session、鉴权、CORS、外部服务和缓存实现。mygo 的配置/日志/ndb/nedis/wechat 等组件逐个评估后替换；保持配置 key、Redis DB/key/TTL、时区、超时、重试和加密方式。连接库升级也需核对错误翻译等默认项。
8. 保留信号处理、五秒优雅退出、熔断探活启停，避免新旧启动逻辑各自启动一个后台任务。若采用 [StartHTTPServer](https://github.com/zjutjh/mygo/blob/main/foundation/httpserver/server.go)，先核对其自动装配的 logger/recovery/requestid；默认 recovery 使用框架回复，需针对旧行为适配。逐步将服务对 Gin 的依赖收敛到边界，先保证可编译、行为一致，再做依赖注入。

**推荐迁移顺序：** 公告/应用列表 → 自定义首页/课表 → 主题与权限 → 登录/绑定/账户 → 失物招领与通知 → 借用/库存/批量导入导出 → 易校园/正方/图书馆等外部调用。可让旧 service 暂时继续被新 controller 调用；模块完全通过对照后再替换其 repository。

**复制参考：** [gbc 命令实现](https://github.com/zjutjh/gbc/tree/main/cmd)、[模板](https://github.com/zjutjh/gbc-template) 的启动和 register 布局；本项目 `main.go`、`config/router`、`app/midwares` 的行为直接保留。

**验收：** 每迁移一组接口，路由清单、响应、鉴权与副作用对照全部通过；旧 Cookie 可在适用的共享会话存储下继续访问；配置可复用；探活只运行一份，退出能完成。

**约束：** `gbc api <key>` 生成的是 mygo 原生元数据与模板代码；选择 swaggo 路线时，应调整团队模板或补充 swag 注释，不能假定它已经生成 swaggo 注释，也不要同时维护两套文档来源。

## Phase 5：生成并发布 Swagger 文档

**如何服务主要目标：** 让接口描述随实现一起变更并自动导出，消除 Apifox 的重复人工维护。

### 推荐路线：swaggo，直接描述旧契约

1. 在入口增加 title/version/BasePath 等总注释，在 handler 旁描述 method/path、参数来源、必填项、响应 DTO 和适用错误码。DTO 从旧结构提取，不从数据库模型推导接口。
2. 固定 swag CLI 及运行时包版本。当前入口使用 `swag init -g main.go -o docs`；移到 cmd/server 后改用 `swag init -g cmd/server/main.go -o docs`。一般无需扫描所有第三方依赖，只有解析外部类型确有需要时才开启相应选项。
3. 通过 gin-swagger 提供文档 UI，应用 import 生成的 docs；另外发布构建生成的 swagger.json / swagger.yaml 供下载。公开 URL 和访问策略由部署配置明确，新增文档路由不进入原业务初始化门禁。
4. BasePath=/api 时，注释的 Router 写 `/announcement [post]` 等相对路径，避免生成 /api/api。Query、JSON 和 multipart 按旧绑定方式注明。
5. HTTP 200 下可能是成功也可能是业务错误。文档写真实的 200 envelope，配合描述/样例列出 code/msg/data；不要为了漂亮写成实际不存在的 400/401。也不要同时用 @Success 200、@Failure 200 定义冲突的两个同状态响应。
6. 文档说明现有 Cookie 登录流程；Swagger 2.0 不原生支持 Cookie 鉴权，不能写成 Bearer/JWT。若需要 UI 调试，在 Cookie Path=/api 下选择同源且位于 /api 的文档 UI/规范地址，通过真实登录请求建立会话；按实际 CORS 验证浏览器带 Cookie。若必须规范化表达 `in: cookie`，采用下面经适配的原生 OpenAPI 3 路线。
7. CI 自动生成、校验 JSON/YAML 和引用完整性；对业务路由清单与规范 paths+methods 比较，明确排除 docs 等新增辅助端点，缺文档或多文档都失败。重生成必须无未提交差异，另用行为测试校验真实响应，因为生成检查本身不能证明注释正确。
8. 文档作为构建产物随服务版本发布。团队可以直接查看 Swagger UI；若仍使用 Apifox，将其作为消费端从固定产物 URL 定期导入，或另行接入经核实的导入 API。停止双向手改覆盖，公共环境不要暴露测试凭据。

依据：[swag 注释与 CLI](https://github.com/swaggo/swag)、[Gin 集成](https://github.com/swaggo/gin-swagger)、[Swagger 2.0 鉴权限制](https://swagger.io/docs/specification/v2_0/authentication/authentication/)。

### 可选路线：保留 mygo 原生 Swagger

mygo + gbc 模板通过 API 的 Info/Request/Response 元数据和 swagger.CM 登记 handler，DocumentHandler 反射 Gin 路由生成 OpenAPI 3.1；不需要 swag CLI，适合愿意统一模板元数据的团队。

采用它之前，需维护一个固定版本的兼容扩展或 fork：把文档 envelope 改为 code/msg/data、成功示例码 1，正确描述旧错误响应和可空数据；补齐现有复杂 query、上传等接口描述能力，并为旧 Cookie 中间件登记 Cookie 安全方案。已核对源码没有公开的 envelope 覆盖配置，不能只换几处 json 标签就宣称兼容。对未登记 handler 会跳过的问题，同样要用路由覆盖检查阻止漏文档。

这条路线可替换推荐路线，但两者应二选一。选择依据是团队能否接受维护该兼容扩展，以及是否必须使用 OpenAPI 3 Cookie 描述；现阶段以降低行为迁移范围为优先，推荐 swaggo。

**验收：** 文档里的路径、参数来源、字段名、数据类型、错误语义与旧接口一致；可从干净检出重新生成；业务路由覆盖率 100%；浏览器调试的 Cookie 行为经过验证；更新代码后无需人工编辑 Apifox。

**约束：** 不把运行时成功扫描到的路由数当作完整性证明，不把默认 message schema 当作旧 msg schema，不为生成文档启动会连接生产库的完整服务。

## Phase 6：总体验证、灰度和回滚演练

**如何服务主要目标：** 用可重现证据确认重构完成，并让切换失败能够恢复旧应用。

**实施与验收：**

- 固定版本工具链下运行 go build ./...、go test ./...、go vet ./...；README 提到的 jsoniter 构建标签若在实际部署使用，需增加相同标签的构建和契约测试，防止 JSON 编码行为变化。
- 从人工 SQL 重建专用测试库，再运行 Gen 和 Swagger；确认 schema、生成模型、查询代码、文档都无意外差异。迁移元数据表排除出业务生成白名单。
- 全量接口基线通过：method/path、绑定和校验、HTTP/业务码、JSON 键与类型、Cookie、初始化/角色矩阵、错误优先级、数据库/缓存/文件和外部调用副作用均匹配。
- 重点验证：历史 Session、课表增删改、主题 false 更新和删除事务、物资软删除及历史借用、库存变化、批量失败语义、导入导出链接、外部服务超时/失败/降级、UTC+8 时间（与 main.go 的 CST 固定时区一致）。
- 只读流量可在隔离副本比对；写请求的验证在可重置夹具中完成，禁止线上双写验证。无显式排序的旧查询不在重构中新增排序，若线上观察存在不稳定结果，要单独说明并处理。
- 灰度环境使用兼容 SQL 和已核验共享会话配置，确认实例之间切换后的登录和缓存行为；预演应用回滚、备份恢复、文件目录挂载和后台任务退出。
- CI 增加固定依赖下载、行为测试、SQL 重建、生成物一致性和文档路由覆盖校验，替换当前会隐式改依赖的 go get . 流程。

**最终完成标准：** 103 处静态注册所对应的实际业务路由全部纳入核验；所有兼容测试通过；应用启动不执行 DDL；新环境由 SQL 可重建；持久化 model/query 可重复生成；Swagger 随构建自动产出，Apifox 不再是另一份人工维护源；旧版本应用回滚经过演练。

**本轮不合并的后续工作：** 统一 API 命名和错误码、修改鉴权模式、修复历史行为问题、增设约束或索引优化、改库存并发策略、替换外部服务协议。这些变更应在兼容重构完成后独立评估和发布。
