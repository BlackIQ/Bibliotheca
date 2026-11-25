package services

import (
	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

type PublisherService struct {
	Repository *repositories.PublisherRepository
}

func NewPublisherService(repository *repositories.PublisherRepository) *PublisherService {
	return &PublisherService{
		Repository: repository,
	}
}

func (s *PublisherService) GetAll() ([]models.Publisher, error) {
	return s.Repository.FindAll()
}

func (s *PublisherService) GetByID(id uuid.UUID) (*models.Publisher, error) {
	return s.Repository.FindByID(id)
}

func (s *PublisherService) Create(data *schemas.CreatePublisherRequest) (*models.Publisher, error) {
	publisher := models.Publisher{
		ID:        uuid.New(),
		Name:      data.Name,
		CountryID: data.CountryID,
	}

	if err := s.Repository.Create(&publisher); err != nil {
		return nil, err
	}

	return &publisher, nil
}

func (s *PublisherService) Update(id uuid.UUID, data *schemas.UpdatePublisherRequest) (*models.Publisher, error) {
	publisher, err := s.Repository.FindByID(id)

	if err != nil {
		return nil, err
	}

	updates := map[string]any{}

	if data.Name != nil {
		updates["name"] = *data.Name
	}
	if data.CountryID != nil {
		updates["country_id"] = *data.CountryID
	}

	if len(updates) > 0 {
		if err := s.Repository.Update(publisher, updates); err != nil {
			return nil, err
		}
	}

	return publisher, nil
}

func (s *PublisherService) Delete(id uuid.UUID) error {
	publisher, err := s.Repository.FindByID(id)

	if err != nil {
		return err
	}

	return s.Repository.Delete(publisher)
}
