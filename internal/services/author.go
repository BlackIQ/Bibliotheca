package services

import (
	"github.com/google/uuid"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/repositories"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

type AuthorService struct {
	Repository *repositories.AuthorRepository
}

func NewAuthorService(repository *repositories.AuthorRepository) *AuthorService {
	return &AuthorService{
		Repository: repository,
	}
}

func (s *AuthorService) GetAll() ([]models.Author, error) {
	return s.Repository.FindAll()
}

func (s *AuthorService) GetByID(id uuid.UUID) (*models.Author, error) {
	return s.Repository.FindByID(id)
}

func (s *AuthorService) Create(data *schemas.CreateAuthorRequest) (*models.Author, error) {
	author := models.Author{
		ID:        uuid.New(),
		FirstName: data.FirstName,
		LastName:  data.LastName,
		CountryID: data.CountryID,
	}

	if err := s.Repository.Create(&author); err != nil {
		return nil, err
	}

	return &author, nil
}

func (s *AuthorService) Update(id uuid.UUID, data *schemas.UpdateAuthorRequest) (*models.Author, error) {
	author, err := s.Repository.FindByID(id)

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
		if err := s.Repository.Update(author, updates); err != nil {
			return nil, err
		}
	}

	return author, nil
}

func (s *AuthorService) Delete(id uuid.UUID) error {
	author, err := s.Repository.FindByID(id)

	if err != nil {
		return err
	}

	return s.Repository.Delete(author)
}
