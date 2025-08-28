package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/services"
)

type BooksHandlers struct {
	service services.BookService
}

func NewBooksHandlers(s services.BookService) *BooksHandlers {
	return &BooksHandlers{service: s}
}

func (b *BooksHandlers) List(c *gin.Context) {
	books, err := b.service.List()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, books)
}

func (b *BooksHandlers) GetByCat(c *gin.Context) {
	category, err := strconv.Atoi(c.Param("cat"))
	if err != nil || category <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "should write posetive category_id"})
		return
	}
	books, err := b.service.SearchByCategory(uint(category))
	if len(books) <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "there is no books with this category"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, books)
}
