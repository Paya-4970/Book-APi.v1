package repository

import (
	"github.com/paya-4970/Book-APi/internal/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	FindByID(id uint) (*models.User, error)
	List() ([]models.User, error)
	Register(user *models.User) error
	Login(phone string) (*models.User, error)
	Create(user *models.User) error
	Update(user *models.User) error
	Delete(id uint) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) UserRepository {
	return &userRepository{db:db}
}

func (u *userRepository) Login(phone string) (*models.User, error) {
	var user models.User
	if err := u.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *userRepository) Register(user *models.User) error {
	return u.db.Create(user).Error
} 

func (u *userRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	if err := u.db.Preload("Plan").First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (u *userRepository) List() ([]models.User, error) {
	var users []models.User
	if err := u.db.Preload("Plan").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) Create(user *models.User) error {
    return r.db.Create(user).Error
}


func (r *userRepository) Update(user *models.User) error {
    return r.db.Save(user).Error
}


func (r *userRepository) Delete(id uint) error {
    return r.db.Delete(&models.User{}, id).Error
}