package main

import (
	"wejh-go/app/compat/legacy"
	"wejh-go/register"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// mount 以与 register.Server 相同的顺序挂载全局中间件并注册全部路由。
func mount(r *gin.Engine) {
	// sql.Open 是惰性的；跳过版本查询与自动 Ping，因此不会连接数据库。
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: "routedump:x@tcp(127.0.0.1:9)/routedump", SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		panic(err)
	}
	r.Use(cors.Default())
	r.Use(legacy.ErrHandler())
	r.NoMethod(legacy.HandleNotFound)
	r.NoRoute(legacy.HandleNotFound)
	r.Use(func(c *gin.Context) { c.Next() }) // 占位 session.Init 的 sessions.Sessions 中间件
	register.Route(r, register.Resources{DB: db})
} // 注册当前仓库的路由
