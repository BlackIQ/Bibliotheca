package repositories

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) FindByID(id uuid.UUID) (*models.User, error) {
	var user models.User

	result := r.DB.First(&user, "id = ?", id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}
