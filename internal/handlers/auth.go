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
	"github.com/BlackIQ/Bibliotheca/internal/utils"
)

func Signup(ctx *gin.Context) {
	var SignupData schemas.SignupRequest

	if errSchema := ctx.ShouldBindJSON(&SignupData); errSchema != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid Body"},
		)
		return
	}

	db := database.GetDB()

	var user models.User

	resultFind := db.Where("email = ?", SignupData.Email).First(&user)

	if resultFind.Error == nil {
		ctx.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{"message": "User already exists"},
		)
		return
	}

	if !errors.Is(resultFind.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": resultFind.Error.Error()},
		)
		return
	}

	hashedPassword, errHash := utils.HashPassword(SignupData.Password)

	if errHash != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": errHash.Error()},
		)
		return
	}

	newUser := models.User{
		ID:           uuid.New(),
		Name:         SignupData.Name,
		Email:        SignupData.Email,
		PasswordHash: string(hashedPassword),
	}

	resultCreate := db.Create(&newUser)

	if resultCreate.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": resultCreate.Error.Error()},
		)
		return
	}

	token, errToken := utils.GenerateJWT(newUser.ID.String())

	if errToken != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": errToken.Error()},
		)
		return
	}

	response := schemas.TokenResponse{
		AccessToken: token,
	}

	ctx.JSON(
		http.StatusCreated,
		response,
	)

}

func Signin(ctx *gin.Context) {
	var SigninData schemas.SigninRequest

	if errSchema := ctx.ShouldBindJSON(&SigninData); errSchema != nil {
		ctx.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"message": "Invalid Body"},
		)
		return
	}

	db := database.GetDB()

	var user models.User

	resultFind := db.Where("email = ?", SigninData.Email).First(&user)

	if errors.Is(resultFind.Error, gorm.ErrRecordNotFound) {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Wrong user name or password"},
		)
		return
	}

	if resultFind.Error != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": resultFind.Error.Error()},
		)
		return
	}

	passwordVerified := utils.VerifyPassword(SigninData.Password, user.PasswordHash)

	if !passwordVerified {
		ctx.AbortWithStatusJSON(
			http.StatusUnauthorized,
			gin.H{"message": "Wrong username or password"},
		)
		return
	}

	token, errToken := utils.GenerateJWT(user.ID.String())

	if errToken != nil {
		ctx.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"message": errToken.Error()},
		)
		return
	}

	response := schemas.TokenResponse{
		AccessToken: token,
	}

	ctx.JSON(
		http.StatusOK,
		response,
	)
}
