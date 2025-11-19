package services

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"eat-meet-admin/config"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
)

type S3Service struct {
	config *config.S3Config
	client *s3.S3
}

func NewS3Service(cfg *config.S3Config) *S3Service {
	// 创建AWS会话
	sess, err := session.NewSession(&aws.Config{
		Region:           aws.String(cfg.Region),
		Credentials:      credentials.NewStaticCredentials(cfg.AccessKey, cfg.SecretKey, ""),
		Endpoint:         aws.String(cfg.Endpoint),
		S3ForcePathStyle: aws.Bool(cfg.ForcePathStyle),
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to create AWS session: %v", err))
	}

	return &S3Service{
		config: cfg,
		client: s3.New(sess),
	}
}

// UploadImage 上传图片文件到S3
func (s *S3Service) UploadImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	defer file.Close()

	// 验证文件类型
	if !s.isValidImageType(header.Filename) {
		return "", fmt.Errorf("不支持的图片格式，仅支持 JPG, JPEG, PNG")
	}

	// 验证文件大小 (最大10MB)
	if header.Size > 10*1024*1024 {
		return "", fmt.Errorf("图片文件过大，最大支持10MB")
	}

	// 读取文件内容
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("读取文件失败: %v", err)
	}

	// 生成唯一文件名
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = ".jpg" // 默认扩展名
	}

	filename := s.generateUniqueFilename(ext)
	key := filename

	// 上传到S3
	_, err = s.client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.config.Bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(fileBytes),
		ContentType: aws.String(s.getContentType(ext)),
		// 移除ACL设置，某些S3兼容服务不支持
		// ACL: aws.String("public-read"),
	})

	if err != nil {
		return "", fmt.Errorf("上传到S3失败: %v", err)
	}

	// 返回完整的URL
	return s.getPublicURL(key), nil
}

// UploadImageFromBytes 从字节数组上传图片到S3
func (s *S3Service) UploadImageFromBytes(data []byte, filename string) (string, error) {
	// 验证文件类型
	if !s.isValidImageType(filename) {
		return "", fmt.Errorf("不支持的图片格式，仅支持 JPG, JPEG, PNG")
	}

	// 验证文件大小 (最大10MB)
	if len(data) > 10*1024*1024 {
		return "", fmt.Errorf("图片文件过大，最大支持10MB")
	}

	// 生成唯一文件名
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		ext = ".jpg" // 默认扩展名
	}

	uniqueFilename := s.generateUniqueFilename(ext)
	key := uniqueFilename

	// 上传到S3
	_, err := s.client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.config.Bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(s.getContentType(ext)),
		// 移除ACL设置，某些S3兼容服务不支持
		// ACL: aws.String("public-read"),
	})

	if err != nil {
		return "", fmt.Errorf("上传到S3失败: %v", err)
	}

	// 返回完整的URL
	return s.getPublicURL(key), nil
}

// DeleteImage 从S3删除图片
func (s *S3Service) DeleteImage(imageURL string) error {
	// 从URL中提取key
	key := s.extractKeyFromURL(imageURL)
	if key == "" {
		return fmt.Errorf("无效的图片URL")
	}

	// 从S3删除
	_, err := s.client.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(s.config.Bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return fmt.Errorf("从S3删除失败: %v", err)
	}

	return nil
}

// isValidImageType 检查文件扩展名是否为支持的图片格式
func (s *S3Service) isValidImageType(filename string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}

// generateUniqueFilename 生成唯一的文件名
func (s *S3Service) generateUniqueFilename(ext string) string {
	// 使用时间戳和随机字符串生成唯一文件名
	timestamp := time.Now().Unix()

	// 生成8位随机字符串
	randomBytes := make([]byte, 6)
	rand.Read(randomBytes)
	randomStr := base64.URLEncoding.EncodeToString(randomBytes)[:8]

	return fmt.Sprintf("%d_%s%s", timestamp, randomStr, ext)
}

// getContentType 根据文件扩展名获取Content-Type
func (s *S3Service) getContentType(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "image/jpeg" // 默认
	}
}

// getPublicURL 获取文件的公开URL
func (s *S3Service) getPublicURL(key string) string {
	// 如果配置了自定义的S3URL，使用它
	if s.config.S3URL != "" {
		return fmt.Sprintf("%s/%s", strings.TrimSuffix(s.config.S3URL, "/"), key)
	}

	// 否则根据Endpoint和ForcePathStyle构建URL
	if s.config.ForcePathStyle {
		// 路径样式: https://endpoint/bucket/key
		return fmt.Sprintf("%s/%s/%s", strings.TrimSuffix(s.config.Endpoint, "/"), s.config.Bucket, key)
	} else {
		// 虚拟主机样式: https://bucket.endpoint/key
		return fmt.Sprintf("https://%s.%s/%s", s.config.Bucket, strings.TrimPrefix(s.config.Endpoint, "https://"), key)
	}
}

// extractKeyFromURL 从URL中提取S3 key
func (s *S3Service) extractKeyFromURL(url string) string {
	// 如果URL包含prefix，提取key部分
	if s.config.Prefix != "" && strings.HasPrefix(url, s.config.Prefix) {
		return strings.TrimPrefix(url, s.config.Prefix)
	}

	// 如果URL包含自定义S3URL，从中提取key
	if s.config.S3URL != "" && strings.HasPrefix(url, s.config.S3URL) {
		parts := strings.Split(strings.TrimPrefix(url, s.config.S3URL), "/")
		if len(parts) > 1 {
			return strings.Join(parts[1:], "/")
		}
	}

	// 尝试从完整URL中提取key
	if s.config.ForcePathStyle {
		// 路径样式: https://endpoint/bucket/key
		parts := strings.Split(url, "/")
		if len(parts) >= 4 && parts[len(parts)-2] == s.config.Bucket {
			return parts[len(parts)-1]
		}
	} else {
		// 虚拟主机样式: https://bucket.endpoint/key
		parts := strings.Split(url, "/")
		if len(parts) >= 4 {
			return strings.Join(parts[3:], "/")
		}
	}

	return ""
}
