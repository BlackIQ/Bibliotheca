package schemas

type CreateCountryRequest struct {
	Name    string `binding:"required" json:"name"`
	IsoCode string `binding:"required" json:"isoCode"`
}

type UpdateCountryRequest struct {
	Name    *string `json:"name"`
	IsoCode *string `json:"isoCode"`
}
