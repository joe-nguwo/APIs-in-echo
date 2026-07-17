package models

import "gorm.io/gorm"

type Transaction struct {
  
    Amount    float64 `gorm:"not null" json:"amount"`
    Type      string  `gorm:"not null" json:"type"`
    AccountID []Account  `gorm:"foreignKey:ID;constraint:OnDelete:CASCADE" json:"account_id"`
    CustomerID []Customer `gorm:"foreignKey:ID;constraint:OnDelete:CASCADE" json:"customer_id"`

	gorm.Model
}

// Account