// Command routedump 以与 main.go 相同的全局中间件顺序构建 Gin 引擎并输出实际注册的路由。
//
// 会话中间件用同等数量的空中间件代替，避免连接 Redis；数据库句柄是不建立连接的 GORM 实例，
// 只用于构造路由依赖（路由注册会创建 Gen 查询对象）。输出用于路由清单的运行时核对。
// mount.go 按当前仓库的布局（register.Route、兼容层中间件）注册路由；scripts/route_inventory.sh 对没有
// register/route.go 的旧树（冻结旧版）改用 legacytree/mount.go.txt（config/router 与 app/midwares）编译。
package main

import (
	"encoding/json"
	"os"
	"sort"

	"github.com/gin-gonic/gin"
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

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery()) // 等同 gin.Default()
	mount(r)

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
