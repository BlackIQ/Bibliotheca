package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/BlackIQ/Bibliotheca/internal/schemas"
	"github.com/BlackIQ/Bibliotheca/internal/services"
)

type PublisherHandler struct {
	Service *services.PublisherService
}

func NewPublisherHandler(service *services.PublisherService) *PublisherHandler {
	return &PublisherHandler{
		Service: service,
	}
}

func (h *PublisherHandler) All(ctx *gin.Context) {
	publishers, err := h.Service.GetAll()

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(http.StatusOK, publishers)
}

func (h *PublisherHandler) One(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	publisher, err := h.Service.GetByID(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
		)
		return
	}

	if err != nil {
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

func (h *PublisherHandler) Create(ctx *gin.Context) {
	var publisherData schemas.CreatePublisherRequest

	if err := ctx.ShouldBindBodyWithJSON(&publisherData); err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": err.Error()},
		)
		return
	}

	newPublisher, err := h.Service.Create(&publisherData)

	if err != nil {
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

func (h *PublisherHandler) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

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

	updatedPublisher, err := h.Service.Update(id, &publisherData)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
		)
		return
	}

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.JSON(
		http.StatusOK,
		updatedPublisher,
	)
}

func (h *PublisherHandler) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid ID"},
		)
		return
	}

	err = h.Service.Delete(id)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusNotFound,
			gin.H{"message": "Publisher not found"},
		)
		return
	}

	if err != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": "Database error"},
		)
		return
	}

	ctx.Status(
		http.StatusNoContent,
	)
}
