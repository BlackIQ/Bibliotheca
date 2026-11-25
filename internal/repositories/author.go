package repositories

import (
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

type AuthorRepository struct {
	DB *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) *AuthorRepository {
	return &AuthorRepository{
		DB: db,
	}
}

func (r *AuthorRepository) FindAll() ([]models.Author, error) {
	var authors []models.Author

	result := r.DB.Find(&authors)

	return authors, result.Error
}

func (r *AuthorRepository) FindByID(id uuid.UUID) (*models.Author, error) {
	var author models.Author

	result := r.DB.First(&author, "id = ?", id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &author, nil
}

func (r *AuthorRepository) Create(author *models.Author) error {
	return r.DB.Create(author).Error
}

func (r *AuthorRepository) Update(author *models.Author, updates map[string]any) error {
	return r.DB.Model(author).Updates(updates).Error
}

func (r *AuthorRepository) Delete(author *models.Author) error {
	return r.DB.Delete(author).Error
}
