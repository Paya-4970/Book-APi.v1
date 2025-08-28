package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/database"
	"github.com/paya-4970/Book-APi/internal/models"
)

func GetPlan(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	var plan models.Plan
	if err := database.DB.Where("id = ?", id).Find(&plan).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, plan)
}

func CreatePlan(c *gin.Context) {
	var plan models.Plan
	err := c.ShouldBindJSON(&plan)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	database.DB.Create(&plan)
	c.JSON(http.StatusCreated, plan)
}