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

func ListPlans(c *gin.Context) {
    var plans []models.Plan
    if err := database.DB.Find(&plans).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, plans)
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

func DeletePlan(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))

    var plan models.Plan
    if err := database.DB.First(&plan, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
        return
    }

    if err := database.DB.Delete(&plan).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Plan deleted successfully"})
}

func UpdatePlan(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))

    var plan models.Plan
    if err := database.DB.First(&plan, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Plan not found"})
        return
    }

    var input models.Plan
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if err := database.DB.Model(&plan).Updates(input).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, plan)
}


