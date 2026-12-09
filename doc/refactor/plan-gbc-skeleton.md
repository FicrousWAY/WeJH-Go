# 计划：启动入口与目录骨架迁移到 gbc-template 形态

状态：S1–S4 全部完成（D-034–D-037，2026-12-09）。Dockerfile 的改写按运行手册留到 Phase 7。执行时按运行手册每批的门禁流程推进，并在 `doc/refactorChangeLog.md` 中记录。

## 1. 目标与边界

**目标**
- `main.go` 改为 gbc-template 的入口：`command.Execute(register.Boot, register.Command, 默认运行器)`。
- 配置加载与资源初始化交给 `kernel.Bootstrap`。
- 引导、路由、命令、定时任务集中到根目录的 `register/` 包（`boot.go`、`route.go`、`cmd.go`、`cron.go`）。
- 让项目今后可以按模板约定扩展：`gbc cron` 生成的任务、`command.Add` 注册的业务命令。

**不变的部分**（行为契约，全部由门禁验证）
- 103 个路由的状态码、响应头、响应体、Cookie、数据库、Redis、文件与外部调用。
- 现有全局中间件顺序：Logger、Recovery、cors.Default、ErrHandler、sessions。
- 404/405 处理。
- HTTP 服务的 2 秒 ReadHeaderTimeout 与 5 秒优雅关停。
- 只运行一个熔断探活。
- 启动失败时的退出码与日志文案。`scripts/verify_no_runtime_ddl.sh`、`verify_schema_baseline.sh` 以及会话存储快速失败检查都依赖这些文案。

**不做的事**
- 不使用 `httpserver.StartHTTPServer`。原因见第 2 节。
- 不添加模板默认的 `/api/health` 与 `/api/swagger.json`。它们会改变路由表（原本返回 404 的路径变成 200），留待 Phase 6/7 单独决定（见第 6 节）。
- 不使用 `gbc api` 改写现有接口：它生成 mygo 原生处理函数（`reply` 的 code/message/data 包络），与兼容层的旧响应格式不同，只适用于将来新增的接口。

## 2. 已核对的差异（mygo v1.6.11 源码）

| mygo 默认行为 | 当前行为 | 处理 |
|---|---|---|
| `httpserver` 全局挂 `requestid.New()`，响应多出 `X-Request-ID` | 无此响应头 | 不用 `StartHTTPServer`，改用自写的兼容启动器 |
| panic 时用 `reply.Fail` 返回 code/message/data JSON | gin 默认 Recovery，返回空 500 | 同上 |
| 关停等待默认 10 秒（`http_server.shutdown_wait_timeout`） | 5 秒 | 同上 |
| 没有 ReadHeaderTimeout | 2 秒 | 同上 |
| 监听失败只打印，进程不退出 | `zap.L().Fatal` 退出 | 同上 |
| 访问日志、错误日志写入 `./logs/access.log`、`./logs/error.log` | 日志经 nlog 桥接写入 | 同上（日志不在契约内，但运维可见） |
| `kernel.Bootstrap` 失败时打印“引导加载资源错误”并 `os.Exit(1)` | 各 `Init` 自行 Fatal，文案各不相同 | 引导函数包装现有 `Init`，失败仍由原 `Init` 输出原文案并退出 |
| `command.Run` 启动时在 stdout 打印“命令[app]开始执行”并写一条 nlog | 无 | 接受；属于运维可见的日志变化，记入决策 |
| `config.Boot` 由 `kernel.Bootstrap` 调用 | `config/config` 在 `init()` 中调用 | 见风险 R1 |

## 3. 风险与对策

- **R1 配置加载时机。** 下列包级变量在程序初始化阶段就读取配置。配置改到 `kernel.Bootstrap` 中加载后，它们会读到空值：
  - `config/api/yxyApi.YxyHost`
  - `config/api/funnelApi.FunnelHost`
  - `config/api/userCenterApi.UserCenterHost`

  对策：先单独一批把它们改为按需读取的函数（或在引导函数中赋值），用门禁加扰动检查 `config-key` 验证；之后再移除 `config/config` 的 `init()`。
- **R2 重复加载配置。** `config.Boot` 只能由 `kernel.Bootstrap` 调用一次；`config/config.Config` 改为在引导后再取 `mygoconfig.Pick()`。`WatchConfig` 保持。
- **R3 引导顺序。** 必须与当前 `main.go` 完全一致：设置时区，然后依次初始化 logger、redis、database（含 schema 版本检查）、circuitBreaker、wechat。`session.Init` 和路由注册需要 gin engine，放在兼容启动器内，顺序保持 cors、ErrHandler、NoMethod/NoRoute、session、routes。
- **R4 命令行参数。** cobra 会新增 `--config`（默认 `conf/`，与现状一致）以及 `help`、`completion`、`server`、`cron` 子命令。不带参数启动的行为不变；对照工具、Dockerfile 和 CI 都以无参数方式启动，需要逐一核对。
- **R5 新增依赖进入二进制。** cobra 已在 mygo 的依赖图中；如果注册 `cron` 子命令，robfig/cron 会进入二进制。需要核对 `go list -deps` 和 go.mod 的变化。
- **R6 熔断探活。** 探活不是 cron 任务，保持为兼容启动器内的单个 goroutine，与 HTTP 服务共用关停信号，避免出现两个探活。

## 4. 分批执行

每批都必须通过：
- 等价门禁（103/103 路由，0 差异）；
- 扰动检查 8/8；
- 路由清单（与冻结版对比，路由集合与中间件链长度不变）；
- 生成代码检查与中文注释审计；
- 下表中该批额外的检查。

| 批次 | 内容 | 额外检查 |
|---|---|---|
| S1 | 三个外部地址改为按需读取；`config/circuitBreaker`、`config/session`、`config/wechat` 确认只在 Init 中读取配置 | 扰动 `config-key` 仍被捕获；慢速套件 |
| S2 | 新建 `register/`：`boot.go`（BootList 包装现有 Init，保留各自 Fatal 文案）、`server.go`（兼容启动器，搬迁现有 main.go 的服务逻辑）、`cmd.go`（`server` 子命令指向同一启动器）。`main.go` 改为 `command.Execute`。`config/config` 去掉 `init()` 加载 | 慢速套件（含关停时序）；`verify_no_runtime_ddl`（8 项启动失败文案）；`verify_schema_baseline`；会话存储快速失败；`--config` 指向其他目录可以启动；`help` 子命令可用 |
| S3 | 路由与依赖组装从 `config/router` 移到 `register/route.go`、`register/deps.go`，删除 `config/router` | 路由清单（`routedump` 工具改为调用 `register.Route`） |
| S4 | `register/cron.go` 空壳与 `cron` 子命令（模板约定）；更新 README、Dockerfile、CI 中的启动说明 | 门禁；`go list -deps` 的新增依赖记录在案 |

建议在 Step 5.4 之前执行：5.4 要把中间件改接到新的会话查询和配置存储，在新骨架上做可以避免改两次。

## 5. 回滚

每批独立可回滚：恢复 `main.go`、`config/config/config.go` 与被移动的文件即可。数据库、Redis 与对外接口都不受影响，不涉及迁移脚本。

## 6. 需要负责人决定

1. 是否在后续单独一步添加模板默认的 `/api/health`（健康检查）与开发、测试环境的 `/api/swagger.json`。它们是新增路由，会改变原本返回 404 的行为。建议放到 Phase 6（Swagger）或 Phase 7（部署）一并处理。
2. 是否接受 `command.Run` 在启动时向 stdout 打印“命令[app]开始执行”等横幅并写入 nlog。不影响接口，但会改变运维看到的启动输出。
