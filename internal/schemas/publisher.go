package schemas

import (
	"github.com/google/uuid"
)

type CreatePublisherRequest struct {
	Name      string    `binding:"required" json:"name"`
	CountryID uuid.UUID `binding:"required" json:"countryID"`
}

type UpdatePublisherRequest struct {
	Name      *string    `json:"name"`
	CountryID *uuid.UUID `json:"countryID"`
}
