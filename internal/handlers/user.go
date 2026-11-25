package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/schemas"
)

func Me(ctx *gin.Context) {
	userValue, exists := ctx.Get("user")

	if !exists {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Unauthorized"},
		)
		return
	}

	user, ok := userValue.(*models.User)

	if !ok {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Invalid user context"},
		)
		return
	}

	response := schemas.UserProfile{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
