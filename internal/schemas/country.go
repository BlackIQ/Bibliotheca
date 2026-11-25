package schemas

type CreateCountryRequest struct {
	Name    string `json:"name" binding:"required"`
	IsoCode string `json:"isoCode" binding:"required"`
}

type UpdateCountryRequest struct {
	Name    *string `json:"name"`
	IsoCode *string `json:"isoCode"`
}
