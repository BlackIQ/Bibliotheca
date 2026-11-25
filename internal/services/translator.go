package services

import (
	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

type TranslatorService struct {
	Repository *repositories.TranslatorRepository
}

func NewTranslatorService(repository *repositories.TranslatorRepository) *TranslatorService {
	return &TranslatorService{
		Repository: repository,
	}
}

func (s *TranslatorService) GetAll() ([]models.Translator, error) {
	return s.Repository.FindAll()
}

func (s *TranslatorService) GetByID(id uuid.UUID) (*models.Translator, error) {
	return s.Repository.FindByID(id)
}

func (s *TranslatorService) Create(data *schemas.CreateTranslatorRequest) (*models.Translator, error) {
	translator := models.Translator{
		ID:        uuid.New(),
		FirstName: data.FirstName,
		LastName:  data.LastName,
		CountryID: data.CountryID,
	}

	if err := s.Repository.Create(&translator); err != nil {
		return nil, err
	}

	return &translator, nil
}

func (s *TranslatorService) Update(id uuid.UUID, data *schemas.UpdateTranslatorRequest) (*models.Translator, error) {
	translator, err := s.Repository.FindByID(id)

	if err != nil {
		return nil, err
	}

	updates := map[string]any{}

	if data.FirstName != nil {
		updates["first_name"] = *data.FirstName
	}
	if data.LastName != nil {
		updates["last_name"] = *data.LastName
	}
	if data.CountryID != nil {
		updates["country_id"] = *data.CountryID
	}

	if len(updates) > 0 {
		if err := s.Repository.Update(translator, updates); err != nil {
			return nil, err
		}
	}

	return translator, nil
}

func (s *TranslatorService) Delete(id uuid.UUID) error {
	translator, err := s.Repository.FindByID(id)

	if err != nil {
		return err
	}

	return s.Repository.Delete(translator)
}
