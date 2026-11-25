package schemas

import (
	"github.com/google/uuid"
)

type CreateTranslatorRequest struct {
	FirstName string    `binding:"required" json:"firstName"`
	LastName  string    `binding:"required" json:"lastName"`
	CountryID uuid.UUID `binding:"required" json:"countryID"`
}

type UpdateTranslatorRequest struct {
	FirstName *string    `json:"firstName"`
	LastName  *string    `json:"lastName"`
	CountryID *uuid.UUID `json:"countryID"`
}
