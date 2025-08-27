package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/app"
)


func InitRouter(e *gin.Engine, a *app.App) {
	v1 := e.Group("/user")
	{
		v1.GET("/get/:id",a.UserHandlers.Get)
	}
}
