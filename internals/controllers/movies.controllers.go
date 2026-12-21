package controllers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type MoviesController struct {
	service *services.MoviesService
}

func NewMoviesController(service *services.MoviesService) *MoviesController {
	return &MoviesController{
		service: service,
	}
}

func (mc *MoviesController) GetAll(ctx *gin.Context) {

	searchParams := dtos.NewMoviesSearchParams()
	title := ctx.Query("title")
	genre := ctx.Query("genre")
	if title != "" {
		searchParams.Title = &title
	}
	if genre != "" {
		searchParams.Genre = &title
	}

	mdgs, errFromService := mc.service.GetAll(
		ctx.Request.Context(),
		searchParams,
	)

	if errFromService != nil {
		log.Println(errFromService.Error.Error())
		ctx.JSON(errFromService.Code, dtos.Response{
			Message: errFromService.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "ok",
		Data:    mdgs,
	})

}

func (mc *MoviesController) GetById(ctx *gin.Context) {
	rawId := ctx.Param("id")
	id, err := strconv.Atoi(rawId)

	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid id",
			Error:   true,
		})
		return
	}

	mrb, errFromService := mc.service.GetById(ctx.Request.Context(), id)
	if errFromService != nil {
		log.Println(errFromService.Error.Error())
		ctx.JSON(errFromService.Code, dtos.Response{
			Message: errFromService.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "ok",
		Data:    mrb,
	})
}

func (mc *MoviesController) Create(ctx *gin.Context) {
	var header dtos.CreationHeaderPermisson
	if err := ctx.ShouldBindHeader(&header); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "unauthorized",
			Error:   true,
		})
		return
	}

	if strings.ToLower(header.Permisson) != "manage" {
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "unauthorized",
			Error:   true,
		})
		return
	}

	var movieBody dtos.MovieRequestBody
	if err := ctx.ShouldBindWith(&movieBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid body data",
			Error:   true,
		})
		return
	}

	errFromService := mc.service.Create(ctx.Request.Context(), movieBody)
	if errFromService != nil {
		log.Println(errFromService.Error.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: errFromService.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusCreated, dtos.Response{
		Message: "success to add new movie",
		Error:   false,
	})
}

func (mc *MoviesController) UpdateById(ctx *gin.Context) {
	var header dtos.CreationHeaderPermisson
	if err := ctx.ShouldBindHeader(&header); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "unauthorized",
			Error:   true,
		})
		return
	}

	if strings.ToLower(header.Permisson) != "manage" {
		ctx.JSON(http.StatusUnauthorized, dtos.Response{
			Message: "unauthorized",
			Error:   true,
		})
		return
	}

	movieIdParam := ctx.Param("id")
	movieId, err := strconv.Atoi(movieIdParam)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid path params",
			Error:   true,
		})
		return
	}

	var movieBody dtos.MovieRequestBody
	if err := ctx.ShouldBindWith(&movieBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid body data",
			Error:   true,
		})
		return
	}

	errFromService := mc.service.UpdateById(ctx.Request.Context(), movieBody, movieId)
	if errFromService != nil {
		log.Println(errFromService.Error.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: errFromService.Error.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "movie updated",
		Error:   false,
	})
}
