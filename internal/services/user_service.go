package services

import (
	"github.com/paya-4970/Book-APi/internal/models"
	"github.com/paya-4970/Book-APi/internal/repository"
)

type UserService interface {
    GetUser(id uint) (*models.User, error)
    ListUsers() ([]models.User, error)
    RegisterUser(user *models.User) error
    LoginUser(phone string) (*models.User, error)
    CreateUser(user *models.User) error
    UpdateUser(user *models.User) error
    DeleteUser(id uint) error
}

type userService struct {
    repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
    return &userService{repo:repo}
}

func (u *userService) LoginUser(phone string) (*models.User, error) {
    return u.repo.Login(phone)
}

func (u *userService) RegisterUser(user *models.User) error {
    return u.repo.Register(user)
}

func (u *userService) GetUser(id uint) (*models.User, error) {
    return u.repo.FindByID(id)
}

func (u *userService) ListUsers() ([]models.User, error) {
    return u.repo.List()
}

func (s *userService) CreateUser(user *models.User) error {
    return s.repo.Create(user)
}


func (s *userService) UpdateUser(user *models.User) error {
    return s.repo.Update(user)
}

func (s *userService) DeleteUser(id uint) error {
    return s.repo.Delete(id)
}