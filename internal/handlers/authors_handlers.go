package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	_"github.com/paya-4970/Book-APi/internal/models"
	"github.com/paya-4970/Book-APi/internal/services"
)

type AuthorsHandlers struct {
	service services.AuthorsServices
}

func NewAuthorsHandlers(s services.AuthorsServices) *AuthorsHandlers {
	return &AuthorsHandlers{service: s}
}

func (h *AuthorsHandlers) List(c *gin.Context) {
	authors, err := h.service.GetList()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(200, authors)
}