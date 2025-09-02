package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/app"
	"github.com/paya-4970/Book-APi/internal/handlers"
)

func InitRouter(e *gin.Engine, a *app.App) {
	v1 := e.Group("/user")
	{
		v1.GET("/get/:id", a.UserHandlers.Get)
		v1.GET("/list", a.UserHandlers.List)
		v1.POST("/create", a.UserHandlers.Create)
		v1.PATCH("/update/:id", a.UserHandlers.Update)
		v1.DELETE("/delete/:id", a.UserHandlers.Delete)
		v1.POST("/register", a.UserHandlers.Register)
		v1.POST("/login", a.UserHandlers.Login)
	}
	v2 := e.Group("/plan")
	{
		v2.GET("/plan/:id", handlers.GetPlan)
		v2.GET("/plans", handlers.ListPlans) 
		v2.POST("/plan", handlers.CreatePlan)
		v2.PUT("/plan/:id", handlers.UpdatePlan)
		v2.DELETE("/plan/:id", handlers.DeletePlan)
	}
	v3 := e.Group("/book")
	{
		v3.GET("/get/:id", a.BooksHandlers.Get)
		v3.GET("/list", a.BooksHandlers.List)
		v3.GET("/get/category/:cat", a.BooksHandlers.GetByCat)
		v3.GET("/get/author/:name", a.BooksHandlers.GetByAuthor)
		v3.GET("/get/title/:title", a.BooksHandlers.GetByTitle)
		v3.PATCH("/update/:id", a.BooksHandlers.Update)
		v3.POST("/create", a.BooksHandlers.Create)
		v3.DELETE("/delete/:id", a.BooksHandlers.Delete)
	}
	v4 := e.Group("/author")
	{
		v4.GET("/list", a.AuthorsHandlers.List)
	}
}
