package handler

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

func AllAuthers(ctx *gin.Context) {
	var authors []models.Author

	db := database.GetDB()

	result := db.Find(&authors)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		authors,
	)
}

func OneAuther(ctx *gin.Context) {
	authorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var author models.Author

	result := db.Where("id = ?", authorId).First(&author)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Author not found"},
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
		author,
	)
}

func CreateAuther(ctx *gin.Context) {
	var authorData schemas.CreateAuthorRequest

	if err := ctx.ShouldBindBodyWithJSON(&authorData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	newAuthor := models.Author{
		ID:        uuid.New(),
		FirstName: authorData.FirstName,
		LastName:  authorData.LastName,
		CountryID: authorData.CountryID,
	}

	result := db.Create(&newAuthor)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusCreated,
		newAuthor,
	)
}

func UpdateAuther(ctx *gin.Context) {
	authorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	var authorData schemas.UpdateAuthorRequest

	if err := ctx.ShouldBindBodyWithJSON(&authorData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	db := database.GetDB()

	var author models.Author

	result := db.Where("id = ?", authorId).First(&author)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Author not found"},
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

	if authorData.FirstName != nil {
		updates["FirstName"] = authorData.FirstName
	}
	if authorData.LastName != nil {
		updates["LastName"] = authorData.LastName
	}
	if authorData.CountryID != nil {
		updates["CountryID"] = authorData.CountryID
	}

	result = db.Model(&author).Updates(updates)

	if result.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		author,
	)
}

func DeleteAuther(ctx *gin.Context) {
	authorId, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	db := database.GetDB()

	var author models.Author

	result := db.Where("id = ?", authorId).First(&author)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Author not found"},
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

	result = db.Delete(&author)

	if result.RowsAffected == 0 {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Author not found"},
		)
		return
	}

	ctx.Status(
		http.StatusNoContent,
	)
}
