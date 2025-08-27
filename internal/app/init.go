package app

import (
	"github.com/paya-4970/Book-APi/internal/handlers"
	"github.com/paya-4970/Book-APi/internal/repository"
	"github.com/paya-4970/Book-APi/internal/services"
	"gorm.io/gorm"
)

type App struct {
	UserHandlers *handlers.UserHandlers
}

func InitApp(db *gorm.DB) *App {
	// USER INIT
	rRepo := repository.NewUserRepo(db)
	rService := services.NewUserService(rRepo)
	rHandler := handlers.NewUserHandler(rService)
	
	return &App{
		UserHandlers: rHandler,
	}
}