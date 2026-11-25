package services

import (
	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

type CountryService struct {
	Repository *repositories.CountryRepository
}

func NewCountryService(repository *repositories.CountryRepository) *CountryService {
	return &CountryService{
		Repository: repository,
	}
}

func (s *CountryService) GetAll() ([]models.Country, error) {
	return s.Repository.FindAll()
}

func (s *CountryService) GetByID(id uuid.UUID) (*models.Country, error) {
	return s.Repository.FindByID(id)
}

func (s *CountryService) Create(data *schemas.CreateCountryRequest) (*models.Country, error) {
	country := models.Country{
		ID:      uuid.New(),
		Name:    data.Name,
		IsoCode: data.IsoCode,
	}

	if err := s.Repository.Create(&country); err != nil {
		return nil, err
	}

	return &country, nil
}

func (s *CountryService) Update(id uuid.UUID, data *schemas.UpdateCountryRequest) (*models.Country, error) {
	country, err := s.Repository.FindByID(id)

	if err != nil {
		return nil, err
	}

	updates := map[string]any{}

	if data.Name != nil {
		updates["name"] = *data.Name
	}
	if data.IsoCode != nil {
		updates["iso_code"] = *data.IsoCode
	}

	if len(updates) > 0 {
		if err := s.Repository.Update(country, updates); err != nil {
			return nil, err
		}
	}

	return country, nil
}

func (s *CountryService) Delete(id uuid.UUID) error {
	country, err := s.Repository.FindByID(id)

	if err != nil {
		return err
	}

	return s.Repository.Delete(country)
}
