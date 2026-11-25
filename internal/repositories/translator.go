package repositories

import (
	"gorm.io/gorm"

	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
)

type TranslatorRepository struct {
	DB *gorm.DB
}

func NewTranslatorRepository(db *gorm.DB) *TranslatorRepository {
	return &TranslatorRepository{
		DB: db,
	}
}

func (r *TranslatorRepository) FindAll() ([]models.Translator, error) {
	var translators []models.Translator

	result := r.DB.Find(&translators)

	return translators, result.Error
}

func (r *TranslatorRepository) FindByID(id uuid.UUID) (*models.Translator, error) {
	var translator models.Translator

	result := r.DB.First(&translator, "id = ?", id)

	if result.Error != nil {
		return nil, result.Error
	}

	return &translator, nil
}

func (r *TranslatorRepository) Create(translator *models.Translator) error {
	return r.DB.Create(translator).Error
}

func (r *TranslatorRepository) Update(translator *models.Translator, updates map[string]any) error {
	return r.DB.Model(translator).Updates(updates).Error
}

func (r *TranslatorRepository) Delete(translator *models.Translator) error {
	return r.DB.Delete(translator).Error
}
