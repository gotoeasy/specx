// 工单系统后端入口。
// 规格投影：ENV-08 连接信息从环境变量读取；ENV-04 MySQL；ENV-01 Go。
package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"ticket-system/internal/auth"
	"ticket-system/internal/config"
	"ticket-system/internal/db"
	"ticket-system/internal/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("配置加载失败: %v", err)
	}

	database, err := db.Open(cfg)
	if err != nil {
		log.Fatalf("数据库启动失败: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("建表失败: %v", err)
	}

	a := auth.New(database, cfg.JWTSecret)
	h := handler.New(database, a)

	r := gin.Default()
	r.Use(corsMiddleware())
	h.Register(r)

	log.Printf("工单系统后端启动: %s", cfg.ListenAddr)
	if err := r.Run(cfg.ListenAddr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// corsMiddleware 允许 Vue 前端跨域（ENV-07）
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
