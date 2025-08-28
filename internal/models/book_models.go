package models

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title   string `json:"title" gorm:"not null; varchar(255)"`
	Summary string `json:"summary"`
	// Author
	Pages    uint   `json:"pages" gorm:"not null"`
	CategoryID uint 
}

type Category struct {
	gorm.Model
	Title string `json:"title" gorm:"not null"`
	Book []Book `gorm:"foreignKey:CategoryID"`
}
