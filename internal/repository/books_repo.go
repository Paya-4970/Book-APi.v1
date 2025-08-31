package repository

import (
	_"strconv"
	"github.com/paya-4970/Book-APi/internal/models"
	"gorm.io/gorm"
)


type BooksRepoRead interface {
	FindByID(id uint) (*models.Book, error)
	List() ([]models.Book, error)
}

type BooksRepoSearch interface {
	FindByAuthor(authorName string) ([]models.Book, error)
	FindByCategory(category uint) ([]models.Book, error)
	FindByTitle(title string) (*models.Book, error)
}

type BooksRepoWrite interface {
	Create(book *models.Book) error
	Update(book *models.Book) error
	Delete(id uint) error
}

type BooksRepository interface {
	BooksRepoRead
	BooksRepoSearch
	BooksRepoWrite
}

type booksRepository struct {
	db *gorm.DB
}

func NewBookRepo(db *gorm.DB) BooksRepository {
	return &booksRepository{db:db}
}

func (b *booksRepository) FindByID(id uint) (*models.Book, error) {
	var book models.Book
	if err := b.db.Preload("Author").First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *booksRepository) List() ([]models.Book, error) {
	var books []models.Book
	if err := r.db.Preload("Author").Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (b *booksRepository) FindByAuthor(authorName string) ([]models.Book, error) {
	var books []models.Book
	var author models.Author
	if err := b.db.Where("name = ?", authorName).First(&author).Error; err != nil {
		return nil, err
	}
	if err := b.db.Preload("Author").Where("author_id = ?", author.ID).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (b *booksRepository) FindByCategory(category uint) ([]models.Book, error) {
	var books []models.Book
	if err := b.db.Preload("Author").Where("category_id = ?", category).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *booksRepository) FindByTitle(title string) (*models.Book, error) {
	var book models.Book
	if err := r.db.Preload("Author").Where("title = ?", title).First(&book).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *booksRepository) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

func (r *booksRepository) Update(book *models.Book) error {
	return r.db.Save(book).Error
}

func (r *booksRepository) Delete(id uint) error {
	return r.db.Delete(&models.Book{}, id).Error
}
