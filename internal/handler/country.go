package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ListCountries(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func OneCountry(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func CreateCountry(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func UpdateCountry(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func DeleteCountry(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
