package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/models"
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
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	user, err := u.service.GetUser(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, user)
}

func (u *UserHandlers) List(c *gin.Context) {
	users, err := u.service.ListUsers()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, users)
}

func (u *UserHandlers) Create(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := u.service.CreateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (u *UserHandlers) Update(c *gin.Context) {
	var user models.User
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error" :"invalid id"})
		return
	}
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" :err.Error()})
		return
	}
	user.ID = uint(id)

	if err := u.service.UpdateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" :err.Error()})
		return
	}
	c.JSON(200, user)
}

func (u *UserHandlers) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error" :"invalid id"})
		return
	}
	if err := u.service.DeleteUser(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" :err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
