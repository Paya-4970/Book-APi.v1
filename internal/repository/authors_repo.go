package repository

import (
	"github.com/paya-4970/Book-APi/internal/models"
	"gorm.io/gorm"
)

type AuthorsRepoRead interface {
	List() ([]models.Author, error)
}

type AuthorsRepoSearch interface {
	SearchByName(authorsName string) (*models.Author, error)
	SearchByBook(bookName string) (*models.Author, error)
}

type AuthorsRepoWrite interface {
	Create(author *models.Author) error
	Update(author *models.Author) error
	Delete(id uint) error
}

type AuthorsRepository interface {
	AuthorsRepoRead
	AuthorsRepoSearch
	AuthorsRepoWrite
}

type authorsRepo struct {
	db *gorm.DB
}

func NewAuthorsRepo(db *gorm.DB) AuthorsRepository {
	return &authorsRepo{db:db}
}

func (r *authorsRepo) List() ([]models.Author, error) {
	var authors []models.Author
	if err := r.db.Preload("Books").Find(&authors).Error; err != nil {
		return nil, err
	}
	for i := range authors {
		for j := range authors[i].Books{
			authors[i].Books[j].Author = nil
		}
	}
	return authors, nil
}

func (r *authorsRepo) SearchByName(authorsName string) (*models.Author, error) {
	var author models.Author
	if err := r.db.Preload("Books").Where("name = ?", authorsName).First(&author).Error; err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *authorsRepo) SearchByBook(bookName string) (*models.Author, error) {
	var author models.Author
	if err := r.db.Preload("Books").Where("books = ?", bookName).First(&author).Error; err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *authorsRepo) Create(author *models.Author) error {
	return r.db.Create(author).Error
}

func (r *authorsRepo) Update(author *models.Author) error {
	return r.db.Save(author).Error
}

func (r *authorsRepo) Delete(id uint) error {
	return r.db.Delete(&models.Author{}, id).Error
}