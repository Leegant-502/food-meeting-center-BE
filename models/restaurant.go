package models

import (
	"time"

	"gorm.io/gorm"
)

// Restaurant 食堂模型
type Restaurant struct {
	ID           uint                `json:"id" gorm:"primaryKey;autoIncrement"`
	Name         string              `json:"name" gorm:"not null;size:255"`
	Canteen      string              `json:"canteen" gorm:"size:255"`
	Description  string              `json:"description" gorm:"size:1000"`
	Location     string              `json:"location" gorm:"size:500"`
	OpeningHours string              `json:"openingHours" gorm:"size:255"`
	Remark       string              `json:"remark" gorm:"size:1000"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt      `json:"-" gorm:"index"`
	Pictures     []RestaurantPicture `json:"pictures" gorm:"foreignKey:RestaurantID;constraint:OnDelete:CASCADE"`
}

// RestaurantPicture 食堂图片模型
type RestaurantPicture struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	RestaurantID *uint     `json:"restaurantId" gorm:"index"`
	PicURL       string    `json:"picUrl" gorm:"size:500"`
	CreatedAt    time.Time `json:"createdAt"`
}
