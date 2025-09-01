package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/paya-4970/Book-APi/configs"
	"github.com/paya-4970/Book-APi/internal/app"
	"github.com/paya-4970/Book-APi/internal/database"
	"github.com/paya-4970/Book-APi/internal/routers"
)

func main() {
	cfg := config.LoadConfig()
	db := database.InitDB(cfg)

	a := app.InitApp(db)
	e := gin.Default()
	e.Static("/images", "./uploads/images")
	routers.InitRouter(e, a)

	log.Fatal(e.Run(":" + cfg.AppPort))
}
