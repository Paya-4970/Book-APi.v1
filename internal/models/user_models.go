package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Firstname  string `json:"firstname" gorm:"not null"`
	Lastname   string `json:"lastname" gorm:"not null"`
	Phone      string `json:"phone" gorm:"type:varchar(20);not null;uniqueIndex"`
	Email      string `json:"email"`
	ActivePlan bool   `json:"active_plan" gorm:"default:false"`
}
