package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/app"
	"github.com/paya-4970/Book-APi/internal/handlers"
)


func InitRouter(e *gin.Engine, a *app.App) {
	v1 := e.Group("/user")
	{
		v1.GET("/get/:id",a.UserHandlers.Get)
	}
	v2 := e.Group("/plan")
	{
		v2.GET("/get/:id", handlers.GetPlan)
		v2.POST("/make",handlers.CreatePlan)
	}
	v3 := e.Group("/book")
	{
		v3.GET("/list", a.BooksHandlers.List)
		v3.GET("/get/category/:cat",a.BooksHandlers.GetByCat)
	}
}
