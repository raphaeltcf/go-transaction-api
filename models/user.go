package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string   `gorm:"unique" json:"username"`
	Password string   `json:"password"`
	Email    string   `json:"email"`
	Name     string   `json:"name"`
	LastName string   `json:"last_name"`
	Phone    string   `json:"phone"`
	Balance  Balance  `gorm:"foreignKey:UserID" json:"balance,omitempty"`
}