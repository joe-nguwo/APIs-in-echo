package models

import (
	"gorm.io/gorm"
)
	



type Account struct {
	ID uint `gorm:"primaryKey;autoIncrement;not null" json:"id"`
	AccountNumber string `gorm:"unique;not null" json:"account_number"`
	Balance float64 `gorm:"not null" json:"balance"`
	CustomerID Customer `gorm:"foreignKey:ID; constraint:OnDelete:CASCADE" ;json:"customer_id"`
	gorm.Model
	

}