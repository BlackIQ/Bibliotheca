package repositories

import (
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

type PublisherRepository struct {
	DB *gorm.DB
}

func NewPublisherRepository(db *gorm.DB) *PublisherRepository {
	return &PublisherRepository{
		DB: db,
	}
}

func (r *PublisherRepository) FindAll() ([]models.Publisher, error) {
	var publishers []models.Publisher

	result := r.DB.Find(&publishers)

	return publishers, result.Error
}

func (r *PublisherRepository) FindByID(id uuid.UUID) (*models.Publisher, error) {
	var publisher models.Publisher

	result := r.DB.First(&publisher, "id = ?", id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &publisher, nil
}

func (r *PublisherRepository) Create(publisher *models.Publisher) error {
	return r.DB.Create(publisher).Error
}

func (r *PublisherRepository) Update(publisher *models.Publisher, updates map[string]any) error {
	return r.DB.Model(publisher).Updates(updates).Error
}

func (r *PublisherRepository) Delete(publisher *models.Publisher) error {
	return r.DB.Delete(publisher).Error
}
