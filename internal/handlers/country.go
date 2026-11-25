package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/database"
	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

func AllCountries(ctx *gin.Context) {
	var countries []models.Country

	db := database.GetDB()

	result := db.Find(&countries)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		countries,
	)
}

func OneCountry(ctx *gin.Context) {
	countryId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var country models.Country

	result := db.Where("id = ?", countryId).First(&country)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Country not found"},
		)
		return
	}

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		country,
	)
}

func CreateCountry(ctx *gin.Context) {
	var countryData schemas.CreateCountryRequest

	if err := ctx.ShouldBindBodyWithJSON(&countryData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	newCountry := models.Country{
		ID:      uuid.New(),
		Name:    countryData.Name,
		IsoCode: countryData.IsoCode,
	}

	result := db.Create(&newCountry)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusCreated,
		newCountry,
	)
}

func UpdateCountry(ctx *gin.Context) {
	countryId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	var countryData schemas.UpdateCountryRequest

	if err := ctx.ShouldBindBodyWithJSON(&countryData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	var country models.Country

	result := db.Where("id = ?", countryId).First(&country)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Country not found"},
		)
		return
	}

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	updates := map[string]any{}

	if countryData.Name != nil {
		updates["Name"] = countryData.Name
	}
	if countryData.IsoCode != nil {
		updates["IsoCode"] = countryData.IsoCode
	}

	result = db.Model(&country).Updates(updates)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		country,
	)
}

func DeleteCountry(ctx *gin.Context) {
	countryId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var country models.Country

	result := db.Where("id = ?", countryId).First(&country)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Country not found"},
		)
		return
	}

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	result = db.Delete(&country)

	if result.RowsAffected == 0 {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Country not found"},
		)
		return
	}

	ctx.Status(
		http.StatusNoContent,
	)
}
