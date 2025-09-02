package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/paya-4970/Book-APi/internal/models"
	"github.com/paya-4970/Book-APi/internal/services"
)

type BooksHandlers struct {
	service services.BookService
}

func NewBooksHandlers(s services.BookService) *BooksHandlers {
	return &BooksHandlers{service: s}
}

func (b *BooksHandlers) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	book, err := b.service.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, book)
}

func (b *BooksHandlers) List(c *gin.Context) {
	books, err := b.service.List()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, books)
}

func (b *BooksHandlers) GetByAuthor(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadGateway, gin.H{"error": "name could not be empty"})
		return
	}
	books, err := b.service.SeachByAuthor(name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(books) <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "there is no author with this name"})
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

func (b *BooksHandlers) GetByTitle(c *gin.Context) {
	title := c.Param("title")
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title cant be nothing"})
		return
	}
	book, err := b.service.SearchByTitle(title)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, book)
}

func (b *BooksHandlers) Create(c *gin.Context) {
	var book models.Book

	book.Title = c.PostForm("title")
	book.Summary = c.PostForm("summary")
	authorID, err := strconv.ParseUint(c.PostForm("author_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author id"})
		return
	}
	book.AuthorID = uint(authorID)

	pages, err := strconv.ParseUint(c.PostForm("pages"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pages"})
		return
	}
	book.Pages = uint(pages)

	categoryID, err := strconv.ParseUint(c.PostForm("category_id"), 10, 32)
	if err != nil {
		book.CategoryID = 0 
	} else {
		book.CategoryID = uint(categoryID)
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "image is required"})
		return
	}

	filename := filepath.Base(file.Filename)
	savePath := filepath.Join("uploads/images", filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save image"})
		return
	}

	book.ImageURL = fmt.Sprintf("http://localhost:8080/images/%s", filename)

	if err := b.service.CreateBook(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, book)
}

func (b *BooksHandlers) Update(c *gin.Context) {
	var book models.Book
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	book.ID = uint(id)
	if err := b.service.UpdateBook(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, book)
}

func (b *BooksHandlers) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := b.service.DeleteBook(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
