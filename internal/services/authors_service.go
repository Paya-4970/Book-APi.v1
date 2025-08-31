package services

import (
	"github.com/paya-4970/Book-APi/internal/models"
	"github.com/paya-4970/Book-APi/internal/repository"
)

type AuthorsServiceRead interface {
	GetList() ([]models.Author, error)
}

type AuthorsServiceSearch interface {
	GetBySearchName(authorsName string) (*models.Author, error)
	GetBySearchBook(bookName string) (*models.Author, error)
}

type AuthorsServiceWrite interface {
	CreateAuthors(author *models.Author) error
	UpdateAuthors(author *models.Author) error
	DeleteAuthors(id uint) error
}

type AuthorsServices interface {
	AuthorsServiceRead
	AuthorsServiceSearch
	AuthorsServiceWrite
}

type authorsService struct {
	repo repository.AuthorsRepository
}

func NewAuthorService(repo repository.AuthorsRepository) AuthorsServices {
	return &authorsService{repo:repo}
}

func (s *authorsService) GetList() ([]models.Author, error) {
	return s.repo.List()
}

func (s *authorsService) GetBySearchName(authorsName string) (*models.Author, error) {
	return s.repo.SearchByName(authorsName)
}

func (s *authorsService) GetBySearchBook(bookName string) (*models.Author, error) {
	return s.repo.SearchByBook(bookName)
}

func (s *authorsService) CreateAuthors(author *models.Author) error {
	return s.repo.Create(author)
}

func (s *authorsService) UpdateAuthors(author *models.Author) error {
	return s.repo.Update(author)
}

func (s *authorsService) DeleteAuthors(id uint) error {
	return s.repo.Delete(id)
}