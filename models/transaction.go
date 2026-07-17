package models

import "gorm.io/gorm"

type Transaction struct {
  
    Amount    float64 `gorm:"not null" json:"amount"`
    Type      string  `gorm:"not null" json:"type"`
    AccountID Account  `gorm:"foreignKey:ID" json:"account_id"`
    CustomerID Customer `gorm:"foreignKey:ID" json:"customer_id"`

	gorm.Model
}

// Account