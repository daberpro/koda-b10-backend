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

	mdgs, err := mc.service.GetAll(
		ctx.Request.Context(),
		ctx.Query("title"),
		ctx.Query("genre"),
	)

	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: err.Error(),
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

	mdg, err := mc.service.GetById(ctx.Request.Context(), id)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: err.Error(),
			Error:   true,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "ok",
		Data:    mdg,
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

	var movieBody dtos.MovieBody
	if err := ctx.ShouldBindWith(&movieBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid body data",
			Error:   true,
		})
		return
	}

	affectedRows, err := mc.service.Create(ctx.Request.Context(), movieBody)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if affectedRows == 0 {
		ctx.JSON(http.StatusConflict, dtos.Response{
			Message: "failed to add new movie",
			Error:   false,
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

	var movieBody dtos.MovieBody
	if err := ctx.ShouldBindWith(&movieBody, binding.JSON); err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusBadRequest, dtos.Response{
			Message: "invalid body data",
			Error:   true,
		})
		return
	}

	affectedRows, err := mc.service.UpdateById(ctx.Request.Context(), movieBody, movieId)
	if err != nil {
		log.Println(err.Error())
		ctx.JSON(http.StatusInternalServerError, dtos.Response{
			Message: "internal server error",
			Error:   true,
		})
		return
	}

	if affectedRows == 0 {
		ctx.JSON(http.StatusNotFound, dtos.Response{
			Message: "failed to update movie",
			Error:   false,
		})
		return
	}

	ctx.JSON(http.StatusOK, dtos.Response{
		Message: "movie updated",
		Error:   false,
	})
}
