package routes

import (
	"eat-meet-admin/config"
	"eat-meet-admin/controllers"
	"eat-meet-admin/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	return SetupRoutesWithConfig(config.LoadConfig())
}

func SetupRoutesWithConfig(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 启用CORS
	r.Use(middleware.CORSMiddleware())

	// 创建控制器
	restaurantController := controllers.NewRestaurantControllerWithS3(cfg)

	// API路由
	api := r.Group("/api")
	{
		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok", "message": "服务运行正常"})
		})

		// 食堂相关路由
		restaurants := api.Group("/restaurants")
		{
			restaurants.GET("", restaurantController.GetRestaurantList)
			restaurants.POST("/batch", restaurantController.BatchUploadRestaurants)
		}

		// 图片相关路由
		pictures := api.Group("/pictures")
		{
			pictures.POST("/upload", restaurantController.UploadPictureFiles)  // 批量上传文件
			pictures.POST("/single", restaurantController.UploadSinglePicture) // 上传单个文件
		}
	}

	return r
}
