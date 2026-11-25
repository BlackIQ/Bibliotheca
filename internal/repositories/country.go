package repositories

import (
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

type CountryRepository struct {
	DB *gorm.DB
}

func NewCountryRepository(db *gorm.DB) *CountryRepository {
	return &CountryRepository{
		DB: db,
	}
}

func (r *CountryRepository) FindAll() ([]models.Country, error) {
	var countries []models.Country

	result := r.DB.Find(&countries)

	return countries, result.Error
}

func (r *CountryRepository) FindByID(id uuid.UUID) (*models.Country, error) {
	var country models.Country

	result := r.DB.First(&country, "id = ?", id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &country, nil
}

func (r *CountryRepository) Create(country *models.Country) error {
	return r.DB.Create(country).Error
}

func (r *CountryRepository) Update(country *models.Country, updates map[string]any) error {
	return r.DB.Model(country).Updates(updates).Error
}

func (r *CountryRepository) Delete(country *models.Country) error {
	return r.DB.Delete(country).Error
}
