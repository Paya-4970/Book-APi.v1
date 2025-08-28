package app

import (
	"github.com/paya-4970/Book-APi/internal/handlers"
	"github.com/paya-4970/Book-APi/internal/repository"
	"github.com/paya-4970/Book-APi/internal/services"
	"gorm.io/gorm"
)

type App struct {
	UserHandlers *handlers.UserHandlers
	BooksHandlers *handlers.BooksHandlers
}

func InitApp(db *gorm.DB) *App {
	// USER INIT
	rRepo := repository.NewUserRepo(db)
	rService := services.NewUserService(rRepo)
	rHandler := handlers.NewUserHandler(rService)

	// BOOKS INIT 
	bRepo := repository.NewBookRepo(db)
	bService := services.NewBookService(bRepo)
	bHandler := handlers.NewBooksHandlers(bService) 
	
	return &App{
		UserHandlers: rHandler,
		BooksHandlers: bHandler,
	}
}