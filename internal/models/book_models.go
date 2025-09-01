package models

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title      string  `json:"title" gorm:"not null; varchar(255)"`
	Summary    string  `json:"summary"`
	AuthorID   uint    `json:"author_id" gorm:"not null"`
	Author     *Author `json:"author,omitempty"`
	Pages      uint    `json:"pages" gorm:"not null"`
	CategoryID uint    `json:"category_id"`
	ImageURL   string  `json:"image_url"`
}



type Category struct {
	gorm.Model
	Title string `json:"title" gorm:"not null"`
	Book  []Book `gorm:"foreignKey:CategoryID"`
}

type Author struct {
	gorm.Model
	Name  string `json:"name" gorm:"not null"`
	Age   uint   `json:"age" gorm:"not null"`
	Books []Book `json:"books,omitempty" `
}
