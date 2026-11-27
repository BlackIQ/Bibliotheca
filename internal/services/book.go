package services

import "github.com/BlackIQ/Bibliotheca/internal/repositories"

type BookService struct {
	Repository *repositories.BookRepository
}

func NewBookService(repository *repositories.BookRepository) *BookService {
	return &BookService{
		Repository: repository,
	}
}
