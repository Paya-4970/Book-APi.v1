package services

import (
	"github.com/paya-4970/Book-APi/internal/models"
	"github.com/paya-4970/Book-APi/internal/repository"
)


type BookServiceRead interface {
	GetByID(id uint) (*models.Book, error)
	List() ([]models.Book, error)
}

type BookServiceSearch interface {
	// SeachByAuthor
	SearchByCategory(categoryID uint) ([]models.Book, error)
	SearchByTitle(title string) (*models.Book, error)
}

type BookServiceWrite interface {
	Create(book *models.Book) error
	Update(book *models.Book) error
	Delete(id uint) error
}

type BookService interface {
	BookServiceRead
	BookServiceSearch
	BookServiceWrite
}

type booksService struct {
	repo repository.BooksRepository
}

func NewBookService(repo repository.BooksRepository) BookService {
	return &booksService{repo:repo}
}

func (b *booksService) GetByID(id uint) (*models.Book, error) {
	return b.repo.FindByID(id)
}

func (b *booksService) List() ([]models.Book, error) {
	return b.repo.List()
}

func (s *booksService) SearchByCategory(categoryID uint) ([]models.Book, error) {
    return s.repo.FindByCategory(categoryID)
}

func (s *booksService) SearchByTitle(title string) (*models.Book, error) {
    return s.repo.FindByTitle(title)
}

func (s *booksService) Create(book *models.Book) error {
    return s.repo.Create(book)
}

func (s *booksService) Update(book *models.Book) error {
    return s.repo.Update(book)
}

func (s *booksService) Delete(id uint) error {
    return s.repo.Delete(id)
}
