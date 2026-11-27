package services

import (
	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
)

type UserService struct {
	Repository *repositories.UserRepository
}

func NewUserService(repository *repositories.UserRepository) *UserService {
	return &UserService{
		Repository: repository,
	}
}

func (s *UserService) GetByID(id uuid.UUID) (*models.User, error) {
	return s.Repository.FindByID(id)
}
