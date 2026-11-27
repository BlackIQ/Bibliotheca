package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/BlackIQ/Bibliotheca/internal/models"
	"github.com/BlackIQ/Bibliotheca/internal/services"
)

type UserHandler struct {
	Service *services.UserService
}

func NewUserHandler(service *services.UserService) *UserHandler {
	return &UserHandler{
		Service: service,
	}
}

func (h *UserHandler) Profile(ctx *gin.Context) {
	userValue, exists := ctx.Get("user")

	if !exists {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Unauthorized"},
		)
		return
	}

	dbUser, ok := userValue.(*models.User)

	if !ok {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Invalid user context"},
		)
		return
	}

	user, err := h.Service.GetByID(dbUser.ID)

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Unauthorized"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		user,
	)
}
