package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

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

func (h *UserHandler) Me(ctx *gin.Context) {
	ctxUserID, exists := ctx.Get("userID")

	if !exists {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Unauthorized"},
		)
		return
	}

	userID, err := uuid.Parse(ctxUserID.(string))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	user, err := h.Service.GetByID(userID)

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
