// Command routedump 以与 main.go 相同的全局中间件顺序构建 Gin 引擎并输出实际注册的路由。
//
// 会话中间件用同等数量的空中间件代替，避免连接 Redis；数据库句柄是不建立连接的 GORM 实例，
// 只用于构造路由依赖（路由注册会创建 Gen 查询对象）。输出用于路由清单的运行时核对。
// 源码按当前仓库的布局（register.Route、兼容层中间件）编写；scripts/route_inventory.sh 对没有 register/route.go 的旧树
// （冻结旧版）改写为 config/router 的 router.Init 与 app/midwares 后再编译。
package main

import (
	"encoding/json"
	"os"
	"sort"

	"wejh-go/app/compat/legacy"
	"wejh-go/config/database"
	"wejh-go/register"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type routeRecord struct {
	Method    string `json:"method"`
	Path      string `json:"path"`
	Handler   string `json:"handler"`
	NHandlers int    `json:"nHandlers"`
}

func main() {
	gin.SetMode(gin.DebugMode)
	gin.DefaultWriter = os.Stderr
	var records []routeRecord
	gin.DebugPrintRouteFunc = func(method, path, handler string, n int) {
		records = append(records, routeRecord{Method: method, Path: path, Handler: handler, NHandlers: n})
	} // 收集路由与处理链长度

	// sql.Open 是惰性的；跳过版本查询与自动 Ping，因此不会连接数据库。
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: "routedump:x@tcp(127.0.0.1:9)/routedump", SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		panic(err)
	}
	database.DB = db

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery()) // 等同 gin.Default()
	r.Use(cors.Default())
	r.Use(legacy.ErrHandler())
	r.NoMethod(legacy.HandleNotFound)
	r.NoRoute(legacy.HandleNotFound)
	r.Use(func(c *gin.Context) { c.Next() }) // 占位 session.Init 的 sessions.Sessions 中间件
	register.Route(r)

	sort.Slice(records, func(i, j int) bool {
		if records[i].Path != records[j].Path {
			return records[i].Path < records[j].Path
		}
		return records[i].Method < records[j].Method
	}) // 按路径和方法排序
	enc := json.NewEncoder(os.Stdout)
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			panic(err)
		}
	}
} // 输出运行时路由清单
