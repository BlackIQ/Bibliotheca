package schemas

import (
	"github.com/google/uuid"
)

type CreateBookRequest struct {
	Title       string    `binding:"required" json:"title"`
	PublisherID uuid.UUID `binding:"required" json:"publisherID"`
}

type UpdateBookRequest struct {
	Title       *string    `json:"title"`
	PublisherID *uuid.UUID `json:"publisherID"`
}
