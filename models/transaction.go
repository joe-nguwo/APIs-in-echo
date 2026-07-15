package models

import "gorm.io/gorm"

type Transaction struct {
  
    Amount    float64 `gorm:"not null" json:"amount"`
    Type      string  `gorm:"not null" json:"type"`
    AccountID uint    `gorm:"not null" json:"account_id"`
	gorm.Model
}