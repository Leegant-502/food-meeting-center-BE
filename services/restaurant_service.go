package services

import (
	"eat-meet-admin/database"
	"eat-meet-admin/dto"
	"eat-meet-admin/models"
	"errors"
	"fmt"
	"mime/multipart"

	"gorm.io/gorm"
)

type RestaurantService struct{}

func NewRestaurantService() *RestaurantService {
	return &RestaurantService{}
}

// GetRestaurantList 获取食堂列表
func (s *RestaurantService) GetRestaurantList(req *dto.RestaurantListRequest) (*dto.RestaurantListResponse, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库连接不可用")
	}

	// 构建查询条件
	query := db.Model(&models.Restaurant{}).Preload("Pictures")

	// 添加搜索条件
	if req.Name != "" {
		query = query.Where("name ILIKE ?", "%"+req.Name+"%")
	}
	if req.Canteen != "" {
		query = query.Where("canteen ILIKE ?", "%"+req.Canteen+"%")
	}
	if req.Location != "" {
		query = query.Where("location ILIKE ?", "%"+req.Location+"%")
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// 分页查询
	offset := (req.Current - 1) * req.PageSize
	var restaurants []models.Restaurant
	if err := query.Offset(offset).Limit(req.PageSize).Find(&restaurants).Error; err != nil {
		return nil, err
	}

	// 转换为响应格式
	list := make([]dto.RestaurantResponse, len(restaurants))
	for i, restaurant := range restaurants {
		list[i] = s.modelToResponse(&restaurant)
	}

	return &dto.RestaurantListResponse{
		List:     list,
		Total:    total,
		Current:  req.Current,
		PageSize: req.PageSize,
	}, nil
}

// BatchUploadRestaurants 批量上传食堂
func (s *RestaurantService) BatchUploadRestaurants(req *dto.BatchUploadRestaurantRequest) (*dto.BatchUploadResponse, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库连接不可用")
	}

	response := &dto.BatchUploadResponse{
		SuccessCount: 0,
		FailedCount:  0,
		Errors:       []string{},
	}

	// 使用事务
	tx := db.Begin()
	if tx.Error != nil {
		return nil, fmt.Errorf("开始事务失败: %v", tx.Error)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i, restaurantReq := range req.Restaurants {
		// 创建食堂
		restaurant := models.Restaurant{
			Name:         restaurantReq.Name,
			Canteen:      restaurantReq.Canteen,
			Description:  restaurantReq.Description,
			Location:     restaurantReq.Location,
			OpeningHours: restaurantReq.OpeningHours,
			Remark:       restaurantReq.Remark,
		}

		if err := tx.Create(&restaurant).Error; err != nil {
			tx.Rollback()                               // 立即回滚整个事务
			response.FailedCount = len(req.Restaurants) // 所有都失败
			errorMsg := fmt.Sprintf("食堂 %d 创建失败: %v", i+1, err)
			response.Errors = append(response.Errors, errorMsg)
			fmt.Printf("错误详情: %s\n", errorMsg) // 添加日志输出
			return response, nil               // 返回部分结果
		}

		// 创建图片
		if len(restaurantReq.Pictures) > 0 {
			pictures := make([]models.RestaurantPicture, len(restaurantReq.Pictures))
			for j, picReq := range restaurantReq.Pictures {
				restaurantID := restaurant.ID
				pictures[j] = models.RestaurantPicture{
					RestaurantID: &restaurantID,
					PicURL:       picReq.URL,
				}
			}

			if err := tx.Create(&pictures).Error; err != nil {
				tx.Rollback()                               // 立即回滚整个事务
				response.FailedCount = len(req.Restaurants) // 所有都失败
				errorMsg := fmt.Sprintf("食堂 %d 的图片创建失败: %v", i+1, err)
				response.Errors = append(response.Errors, errorMsg)
				fmt.Printf("错误详情: %s\n", errorMsg) // 添加日志输出
				return response, nil               // 返回部分结果
			}
		}

		response.SuccessCount++
		fmt.Printf("成功创建食堂: %s\n", restaurant.Name) // 添加成功日志
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("提交事务失败: %v", err)
	}

	return response, nil
}

// modelToResponse 将模型转换为响应格式
func (s *RestaurantService) modelToResponse(restaurant *models.Restaurant) dto.RestaurantResponse {
	response := dto.RestaurantResponse{
		ID:           restaurant.ID,
		Name:         restaurant.Name,
		Canteen:      restaurant.Canteen,
		Description:  restaurant.Description,
		Location:     restaurant.Location,
		OpeningHours: restaurant.OpeningHours,
		Remark:       restaurant.Remark,
	}

	// 转换图片
	if len(restaurant.Pictures) > 0 {
		response.Pictures = make([]dto.PictureResponse, len(restaurant.Pictures))
		for i, pic := range restaurant.Pictures {
			response.Pictures[i] = dto.PictureResponse{
				ID:  pic.ID,
				URL: pic.PicURL,
			}
		}
	}

	return response
}

// UploadPictureFiles 批量上传图片文件
func (s *RestaurantService) UploadPictureFiles(req *dto.BatchUploadPictureFileRequest, s3Service *S3Service) (*dto.BatchUploadPictureFileResponse, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库连接不可用")
	}

	response := &dto.BatchUploadPictureFileResponse{
		SuccessCount: 0,
		FailedCount:  0,
		Results:      []dto.PictureUploadResponse{},
		Errors:       []string{},
	}

	// 验证食堂是否存在
	var restaurant models.Restaurant
	if err := db.First(&restaurant, req.RestaurantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("食堂ID %d 不存在", req.RestaurantID)
		}
		return nil, err
	}

	// 使用事务
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for i, fileHeader := range req.Files {
		// 打开文件
		file, err := fileHeader.Open()
		if err != nil {
			response.FailedCount++
			response.Errors = append(response.Errors, fmt.Sprintf("文件 %d 打开失败: %v", i+1, err))
			continue
		}

		// 上传到S3
		url, err := s3Service.UploadImage(file, fileHeader)
		file.Close()
		if err != nil {
			response.FailedCount++
			response.Errors = append(response.Errors, fmt.Sprintf("文件 %d 上传失败: %v", i+1, err))
			continue
		}

		// 创建图片记录
		picture := models.RestaurantPicture{
			RestaurantID: &req.RestaurantID,
			PicURL:       url,
		}

		if err := tx.Create(&picture).Error; err != nil {
			response.FailedCount++
			response.Errors = append(response.Errors, fmt.Sprintf("文件 %d 数据库保存失败: %v", i+1, err))
			continue
		}

		response.SuccessCount++
		response.Results = append(response.Results, dto.PictureUploadResponse{
			ID:  picture.ID,
			URL: picture.PicURL,
			Alt: "",
		})
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return response, nil
}

// UploadSinglePicture 上传单个图片文件
func (s *RestaurantService) UploadSinglePicture(req *dto.PictureUploadRequest, file multipart.File, header *multipart.FileHeader, s3Service *S3Service) (*dto.PictureUploadResponse, error) {
	db := database.GetDB()
	if db == nil {
		return nil, fmt.Errorf("数据库连接不可用")
	}

	// 验证食堂是否存在
	var restaurant models.Restaurant
	if err := db.First(&restaurant, req.RestaurantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("食堂ID %d 不存在", req.RestaurantID)
		}
		return nil, err
	}

	// 上传到S3
	url, err := s3Service.UploadImage(file, header)
	if err != nil {
		return nil, fmt.Errorf("上传失败: %v", err)
	}

	// 创建图片记录
	picture := models.RestaurantPicture{
		RestaurantID: &req.RestaurantID,
		PicURL:       url,
	}

	if err := db.Create(&picture).Error; err != nil {
		return nil, fmt.Errorf("数据库保存失败: %v", err)
	}

	return &dto.PictureUploadResponse{
		ID:  picture.ID,
		URL: picture.PicURL,
		Alt: req.Alt,
	}, nil
}
