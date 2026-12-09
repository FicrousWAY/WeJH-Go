# WeJH-Go

[![Go](https://github.com/zjutjh/wejh-go/actions/workflows/go-build-test.yml/badge.svg)](https://github.com/zjutjh/wejh-go/actions/workflows/go-build-test.yml)

一个用 go 写成的微精弘后端服务项目

## 如何开始

在项目根目录下执行

```bash
go build
```

然后直接运行编译出来的程序就行了（不带参数即启动 HTTP 服务）

> 自重构起发布构建不再带 `-tags=jsoniter`，使用标准库 `encoding/json`（与 gbc 模板一致）。
> 两种编码在等价校验中输出完全一致，见 doc/refactor/decisions.md D-008。

### 启动参数与命令（gbc-template 约定）

入口按 [gbc-template](https://github.com/zjutjh/gbc-template) 的方式启动：`main.go` 调用 mygo 的 `command.Execute`，
引导器、路由、命令与定时任务集中在 `register/` 目录。

```bash
./wejh-go                         # 启动 HTTP 服务（默认命令）
./wejh-go server                  # 同上
./wejh-go --config ./conf/        # 指定配置目录（默认 conf/，读取其中的 config.yaml）
./wejh-go cron                    # 独立运行 register/cron.go 中 Cron 登记的定时任务
./wejh-go help                    # 查看全部命令
```

| 文件 | 作用 |
| --- | --- |
| `register/boot.go` | 引导器：配置、外部服务地址、日志、Redis、数据库（含表结构版本检查）、熔断器、微信 |
| `register/server.go` | HTTP 服务（兼容旧版的中间件顺序、2 秒读头超时、5 秒优雅关停） |
| `register/route*.go`、`register/deps.go` | 路由注册与依赖组装 |
| `register/cmd.go` | 命令注册（`server`、`cron`，业务命令用 `command.Add` 添加） |
| `register/cron.go` | 定时任务：`CronWithHTTPServer` 随 HTTP 服务运行（有任务时才启动），`Cron` 由 `cron` 命令运行 |

新增定时任务可以用 `gbc cron <名称>` 生成，再到 `register/cron.go` 中登记。
运行 `cron` 命令或登记了伴生任务时，mygo 会写入 `./logs/cron.log`（配置 `cron.log.error_filename` 可修改）。
启动时程序会在标准输出打印“命令[app]开始执行”，不需要时在 config.yaml 中设置 `command.output: false`。

## 风格规范说明

> 为了拯救有强迫症的开发者，请遵守下面的几个小小的约定吧（笑）

1. 所有的文件/文件夹名采用小驼峰命名(首单词全小写，后面的单词首字母大写）
2. 代码采用tab制表符缩进而不是空格（Go 的默认风格）

## 配置系统说明

采用了viper这个配置文件库，方便读取配置信息。

[viper 使用教程](https://www.liwenzhou.com/posts/Go/viper_tutorial/#autoid-1-4-3)

> 本程序采用的是自定义了 viper 对象的写法，和教程中的写法大同小异
> 有什么区别的话看看这个库的源码，和现在conf文件夹中的代码应该就懂了（吧

```go
// 就是这种写法，新建了一个 Viper 指针然后进行操作，而不是直接用 包内置的函数
x := viper.New()
y := viper.New()

x.SetDefault("ContentDir", "content")
y.SetDefault("ContentDir", "foobar")
//...
```

其中 conf/config.yaml 是程序的配置文件，采用 yaml 格式（mygo 配置格式）。

> 为什么不把所有配置信息写在不同的go程序呢？
> 因为这样就能采用 yaml 之类的通用配置文件格式，
> 方便日后移植到不同的语言上~~（我这次搬运数据好痛苦啊）~~，
> 同时也方便日后程序写入配置

通过在项目根目录下执行以下命令来生成配置文件

```bash
cp conf/config.example.yaml conf/config.yaml
```

> 配置已改为 mygo 格式，从 `conf/config.yaml` 读取（旧版为根目录 `config.yaml`）。
> 旧键与新键的对应关系见 doc/refactor/decisions.md D-009。

yaml 的格式就自己百度/Google吧，建议学会了以后在看下面的内容

### 如何添加自己的配置

如果要添加自己的配置，可以在 config 中添加一个对象（键值对），然后 在这个对象中添加你想要的配置 **（可以参考之前的设置）**。 之后所有的配置都会被读入 conf 包 中的 Config 变量

> PS: 程序会自动监视配置文件，如果配置文件发生了变化，程序会自动更新

## Contributing

If you are interested in reporting/fixing issues and contributing directly to the code base, please see [CONTRIBUTING.md](doc/CONTRIBUTING.md) for more information on what we're looking for and how to get started.

## License

[MIT](https://github.com/zjutjh/wejh-go/blob/master/LICENSE)
