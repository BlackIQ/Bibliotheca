package middlewares

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/database"
	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/utils"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		if authHeader == "" {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"message": "Missing authorization header"},
			)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"message": "Invalid authorization header"},
			)
			return
		}

		userID, err := utils.VerifyJWT(parts[1])

		if err != nil {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"message": "Invalid or expired token"},
			)
			return
		}

		db := database.GetDB()

		var user models.User

		result := db.Where("id = ?", userID).First(&user)

		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			ctx.AbortWithStatusJSON(
				http.StatusUnauthorized,
				gin.H{"message": "Unauthorized"},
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

		ctx.Set("userID", &user.ID)
		ctx.Set("user", &user)

		ctx.Next()
	}
}
