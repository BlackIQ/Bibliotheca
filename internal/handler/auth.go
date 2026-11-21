package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Signup(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}

func Signin(ctx *gin.Context) {
	ctx.Status(http.StatusOK)
}
