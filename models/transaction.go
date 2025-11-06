package models

import (
	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	FromUserID   uint    `json:"from_user_id"`
	ToUserID     uint    `json:"to_user_id"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
}
