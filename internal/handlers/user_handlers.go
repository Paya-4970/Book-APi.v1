package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/services"
)

type UserHandlers struct {
	service services.UserService
}

func NewUserHandler(s services.UserService) *UserHandlers {
	return &UserHandlers{service: s}
}

func (u *UserHandlers) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0{
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid id"})
		return
	}

	user, err := u.service.GetUser(uint(id)) 
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, user)
}