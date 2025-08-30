package database

import (
	"log"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"github.com/paya-4970/Book-APi/configs"
	"github.com/paya-4970/Book-APi/internal/models"
)

var DB *gorm.DB

func InitDB(cfg config.Config) *gorm.DB {
	var err error
	DB, err = gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("cannot connect to database: %v", err)
	}
	// AutoMigrate مدل‌ها
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Plan{},
		&models.Category{},
		&models.Author{},
		&models.Book{},
	); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
	return DB
}
