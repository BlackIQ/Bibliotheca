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

func AllPublishers(ctx *gin.Context) {
	var publishers []models.Publisher

	db := database.GetDB()

	result := db.Find(&publishers)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		publishers,
	)
}

func OnePublisher(ctx *gin.Context) {
	publisherId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var publisher models.Publisher

	result := db.Where("id = ?", publisherId).First(&publisher)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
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
		publisher,
	)
}

func CreatePublisher(ctx *gin.Context) {
	var publisherData schemas.CreatePublisherRequest

	if err := ctx.ShouldBindBodyWithJSON(&publisherData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	newPublisher := models.Publisher{
		ID:        uuid.New(),
		Name:      publisherData.Name,
		CountryID: publisherData.CountryID,
	}

	result := db.Create(&newPublisher)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusCreated,
		newPublisher,
	)
}

func UpdatePublisher(ctx *gin.Context) {
	publisherId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	var publisherData schemas.UpdatePublisherRequest

	if err := ctx.ShouldBindBodyWithJSON(&publisherData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	var publisher models.Publisher

	result := db.Where("id = ?", publisherId).First(&publisher)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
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

	if publisherData.Name != nil {
		updates["Name"] = publisherData.Name
	}
	if publisherData.CountryID != nil {
		updates["CountryID"] = publisherData.CountryID
	}

	result = db.Model(&publisher).Updates(updates)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		publisher,
	)
}

func DeletePublisher(ctx *gin.Context) {
	publisherId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var publisher models.Publisher

	result := db.Where("id = ?", publisherId).First(&publisher)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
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

	result = db.Delete(&publisher)

	if result.RowsAffected == 0 {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
		)
		return
	}

	ctx.Status(
		http.StatusNoContent,
	)
}
