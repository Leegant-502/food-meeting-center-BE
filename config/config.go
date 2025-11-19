package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Database DatabaseConfig
	Server   ServerConfig
	S3       S3Config
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type ServerConfig struct {
	Port string
}

type S3Config struct {
	AccessKey      string
	SecretKey      string
	Region         string
	Bucket         string
	Endpoint       string
	S3URL          string
	Prefix         string
	ForcePathStyle bool
}

// LoadConfig 加载配置文件
func LoadConfig() *Config {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	return &Config{
		Database: loadDBConfig(),
		Server:   loadServerConfig(),
		S3:       loadS3Config(),
	}
}

// loadDBConfig 加载数据库配置
func loadDBConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   os.Getenv("DB_NAME"),
		SSLMode:  os.Getenv("DB_SSLMODE"),
	}
}

// loadServerConfig 加载服务器配置
func loadServerConfig() ServerConfig {
	return ServerConfig{
		Port: getEnv("SERVER_PORT", "8080"),
	}
}

// loadS3Config 加载 S3 配置
func loadS3Config() S3Config {
	return S3Config{
		AccessKey:      os.Getenv("s3_access_key_id"),
		SecretKey:      os.Getenv("s3_access_key_secret"),
		Region:         getEnv("region", "us-east-1"),
		Bucket:         os.Getenv("bucket_name"),
		Endpoint:       os.Getenv("s3_endpoint"),
		S3URL:          os.Getenv("s3_url"),
		Prefix:         "", // 默认为空，不使用前缀
		ForcePathStyle: true, // 修改为true，使用路径样式
	}
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
