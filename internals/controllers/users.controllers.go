package controllers

import (
	"log"
	"net/http"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type UsersController struct {
	us *services.UserServices
}

func NewUserService(us *services.UserServices) *UsersController {
	return &UsersController{us: us}
}

func (uc *UsersController) GetAll(ctx *gin.Context) {
	users := uc.us.GetAll()
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    users,
	})
}

func (uc *UsersController) GetByEmail(ctx *gin.Context) {
	user, err := uc.us.GetByEmail(ctx.Param("email"))
	if err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}
	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Ok",
		Data:    user,
	})
}

func (uc *UsersController) Register(ctx *gin.Context) {
	urb := dtos.UserRequestBody{}
	if err := ctx.ShouldBindWith(&urb, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
		})
		return
	}

	if err := uc.us.CreateNewUser(urb); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User created",
	})
}

func (uc *UsersController) UpdateByEmail(ctx *gin.Context) {
	urb := dtos.UserRequestBody{}
	if err := ctx.ShouldBindWith(&urb, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
		})
		return
	}

	if err := uc.us.UpdateByEmail(urb, ctx.Param("email")); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "User updated",
	})
}

func (uc *UsersController) DeleteByEmail(ctx *gin.Context) {
	if err := uc.us.DeleteByEmail(ctx.Param("email")); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "Success deleted user",
	})
}

func (uc *UsersController) Login(ctx *gin.Context) {

	urb := dtos.UserRequestBody{}
	if err := ctx.ShouldBindWith(&urb, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
		})
		return
	}

	if err := uc.us.ValidateCredential(urb); err != nil {
		log.Println(err.Error.Error())
		ctx.JSON(err.Code, dtos.Response{
			Message: err.Error.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "User valid",
	})

}
