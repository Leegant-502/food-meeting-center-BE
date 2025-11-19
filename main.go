package main

import (
	"eat-meet-admin/config"
	"eat-meet-admin/database"
	"eat-meet-admin/routes"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	if err := database.InitDatabase(cfg); err != nil {
		log.Printf("Warning: Failed to initialize database: %v", err)
		log.Println("Application will run without database functionality")
	}

	// 设置Gin模式
	if cfg.Server.Port == "8080" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 设置路由
	router := routes.SetupRoutesWithConfig(cfg)

	// 启动服务器
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
