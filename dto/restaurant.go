package dto

import "mime/multipart"

// RestaurantListRequest 获取食堂列表请求
type RestaurantListRequest struct {
	Current  int    `form:"current" binding:"min=1"`
	PageSize int    `form:"pageSize" binding:"min=1,max=100"`
	Name     string `form:"name"`
	Canteen  string `form:"canteen"`
	Location string `form:"location"`
}

// RestaurantResponse 食堂响应
type RestaurantResponse struct {
	ID           uint              `json:"id"`
	Name         string            `json:"name"`
	Canteen      string            `json:"canteen"`
	Description  string            `json:"description"`
	Location     string            `json:"location"`
	OpeningHours string            `json:"openingHours"`
	Remark       string            `json:"remark"`
	Pictures     []PictureResponse `json:"pictures,omitempty"`
}

// PictureResponse 图片响应
type PictureResponse struct {
	ID  uint   `json:"id"`
	URL string `json:"url"`
	Alt string `json:"alt"`
}

// RestaurantListResponse 食堂列表响应
type RestaurantListResponse struct {
	List     []RestaurantResponse `json:"list"`
	Total    int64                `json:"total"`
	Current  int                  `json:"current"`
	PageSize int                  `json:"pageSize"`
}

// BatchUploadRestaurantRequest 批量上传食堂请求
type BatchUploadRestaurantRequest struct {
	Restaurants []RestaurantCreateRequest `json:"restaurants" binding:"required,min=1,max=50"`
}

// RestaurantCreateRequest 创建食堂请求
type RestaurantCreateRequest struct {
	Name         string                 `json:"name" binding:"required,max=255"`
	Canteen      string                 `json:"canteen" binding:"max=255"`
	Description  string                 `json:"description" binding:"max=1000"`
	Location     string                 `json:"location" binding:"max=500"`
	OpeningHours string                 `json:"openingHours" binding:"max=255"`
	Remark       string                 `json:"remark" binding:"max=1000"`
	Pictures     []PictureCreateRequest `json:"pictures"`
}

// PictureCreateRequest 创建图片请求
type PictureCreateRequest struct {
	RestaurantID uint   `json:"restaurantId" binding:"required"`
	URL          string `json:"url" binding:"omitempty,url,max=500"`
	Alt          string `json:"alt" binding:"max=255"`
}

// BatchUploadPictureRequest 批量上传图片请求
type BatchUploadPictureRequest struct {
	Pictures []PictureCreateRequest `json:"pictures" binding:"required,min=1,max=100"`
}

// PictureUploadRequest 单个图片上传请求
type PictureUploadRequest struct {
	RestaurantID uint   `form:"restaurantId" binding:"required"`
	Alt          string `form:"alt" binding:"max=255"`
}

// BatchUploadPictureFileRequest 批量上传图片文件请求
type BatchUploadPictureFileRequest struct {
	RestaurantID uint                    `form:"restaurantId" binding:"required"`
	Files        []*multipart.FileHeader `form:"files" binding:"required,min=1,max=10"`
}

// PictureUploadResponse 图片上传响应
type PictureUploadResponse struct {
	ID  uint   `json:"id"`
	URL string `json:"url"`
	Alt string `json:"alt"`
}

// BatchUploadPictureFileResponse 批量上传图片文件响应
type BatchUploadPictureFileResponse struct {
	SuccessCount int                     `json:"successCount"`
	FailedCount  int                     `json:"failedCount"`
	Results      []PictureUploadResponse `json:"results"`
	Errors       []string                `json:"errors,omitempty"`
}

// BatchUploadResponse 批量上传响应
type BatchUploadResponse struct {
	SuccessCount int      `json:"successCount"`
	FailedCount  int      `json:"failedCount"`
	Errors       []string `json:"errors,omitempty"`
}
