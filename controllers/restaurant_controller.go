package controllers

import (
	"eat-meet-admin/config"
	"eat-meet-admin/dto"
	"eat-meet-admin/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RestaurantController struct {
	restaurantService *services.RestaurantService
	s3Service         *services.S3Service
}

func NewRestaurantController() *RestaurantController {
	return &RestaurantController{
		restaurantService: services.NewRestaurantService(),
	}
}

func NewRestaurantControllerWithS3(cfg *config.Config) *RestaurantController {
	return &RestaurantController{
		restaurantService: services.NewRestaurantService(),
		s3Service:         services.NewS3Service(&cfg.S3),
	}
}

// GetRestaurantList 获取食堂列表
func (c *RestaurantController) GetRestaurantList(ctx *gin.Context) {
	var req dto.RestaurantListRequest

	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值（只有在参数为0时才设置）
	if req.Current == 0 {
		req.Current = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	// 确保最小值和最大值
	if req.Current < 1 {
		req.Current = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	response, err := c.restaurantService.GetRestaurantList(&req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取食堂列表失败"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// BatchUploadRestaurants 批量上传食堂
func (c *RestaurantController) BatchUploadRestaurants(ctx *gin.Context) {
	var req dto.BatchUploadRestaurantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := c.restaurantService.BatchUploadRestaurants(&req)
	if err != nil {
		// 返回详细的错误信息
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// UploadPictureFiles 批量上传图片文件
func (c *RestaurantController) UploadPictureFiles(ctx *gin.Context) {
	var req dto.BatchUploadPictureFileRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if c.s3Service == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "S3服务未初始化"})
		return
	}

	response, err := c.restaurantService.UploadPictureFiles(&req, c.s3Service)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "批量上传图片文件失败"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// UploadSinglePicture 上传单个图片文件
func (c *RestaurantController) UploadSinglePicture(ctx *gin.Context) {
	var req dto.PictureUploadRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "获取文件失败"})
		return
	}
	defer file.Close()

	if c.s3Service == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "S3服务未初始化"})
		return
	}

	response, err := c.restaurantService.UploadSinglePicture(&req, file, header, c.s3Service)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "上传图片失败"})
		return
	}

	ctx.JSON(http.StatusOK, response)
}
