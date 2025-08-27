package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/labstack/echo/v4"
	"github.com/paya-4970/Book-APi/config"
	"github.com/paya-4970/Book-APi/internal/database"
	"github.com/paya-4970/Book-APi/internal/routers"
)

func main() {
	cfg := config.LoadConfig()
	database.InitDB(cfg)

	e := gin.Default()
	routers.InitRouter(e)

	log.Fatal(e.RUN(":" + cfg.AppPort))
}
