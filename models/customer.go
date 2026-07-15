package models

import (
	"gorm.io/gorm"
)
	



type Customer struct {
    ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
    Fname string `gorm:"not null" json:"fname"`
    Lname string `gorm:"not null" json:"lname"`
    Email string `gorm:"unique;not null" json:"email"`
	gorm.Model
}