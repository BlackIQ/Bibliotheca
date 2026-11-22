package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/models"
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

	ctx.JSON(
		http.StatusOK,
		user,
	)

}
