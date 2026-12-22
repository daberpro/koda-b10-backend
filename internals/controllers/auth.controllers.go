package controllers

import (
	"log"
	"net/http"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type AuthController struct {
	us *services.UserServices
}

func NewAuthController(us *services.UserServices) *AuthController {
	return &AuthController{us: us}
}

func (ac *AuthController) Register(ctx *gin.Context) {
	urb := dtos.UserRequestBody{}
	if err := ctx.ShouldBindWith(&urb, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ac.us.CreateNewUser(urb); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User created",
	})
}

func (ac *AuthController) Login(ctx *gin.Context) {

	urb := dtos.UserRequestBody{}
	if err := ctx.ShouldBindWith(&urb, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if err := ac.us.ValidateCredential(urb); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "User valid",
	})

}
