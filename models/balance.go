package models

import (
	"gorm.io/gorm"
)

type Balance struct {
	gorm.Model
	UserID uint    `gorm:"uniqueIndex;not null" json:"user_id"`
	Amount float64 `json:"amount" gorm:"default:0"`
}

