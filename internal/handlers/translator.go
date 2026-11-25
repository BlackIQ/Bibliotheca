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

func AllTranslators(ctx *gin.Context) {
	var translators []models.Translator

	db := database.GetDB()

	result := db.Find(&translators)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		translators,
	)
}

func OneTranslator(ctx *gin.Context) {
	translatorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var translator models.Translator

	result := db.Where("id = ?", translatorId).First(&translator)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Translator not found"},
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
		translator,
	)
}

func CreateTranslator(ctx *gin.Context) {
	var translatorData schemas.CreateTranslatorRequest

	if err := ctx.ShouldBindBodyWithJSON(&translatorData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	newTranslator := models.Translator{
		ID:        uuid.New(),
		FirstName: translatorData.FirstName,
		LastName:  translatorData.LastName,
		CountryID: translatorData.CountryID,
	}

	result := db.Create(&newTranslator)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusCreated,
		newTranslator,
	)
}

func UpdateTranslator(ctx *gin.Context) {
	translatorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	var translatorData schemas.UpdateTranslatorRequest

	if err := ctx.ShouldBindBodyWithJSON(&translatorData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	var translator models.Translator

	result := db.Where("id = ?", translatorId).First(&translator)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Translator not found"},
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

	if translatorData.FirstName != nil {
		updates["FirstName"] = translatorData.FirstName
	}
	if translatorData.LastName != nil {
		updates["LastName"] = translatorData.LastName
	}
	if translatorData.CountryID != nil {
		updates["CountryID"] = translatorData.CountryID
	}

	result = db.Model(&translator).Updates(updates)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		translator,
	)
}

func DeleteTranslator(ctx *gin.Context) {
	translatorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var translator models.Translator

	result := db.Where("id = ?", translatorId).First(&translator)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Translator not found"},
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

	result = db.Delete(&translator)

	if result.RowsAffected == 0 {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Translator not found"},
		)
		return
	}

	ctx.Status(
		http.StatusNoContent,
	)
}
