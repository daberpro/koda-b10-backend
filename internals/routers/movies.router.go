package routers

import (
	"github.com/daberpro/koda-b10-backend/internals/controllers"
	"github.com/daberpro/koda-b10-backend/internals/repositories"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitMovieRouters(router *gin.Engine, dbconn *pgxpool.Pool) {

	mr := repositories.NewMoviesRepositories(dbconn)
	ms := services.NewMoviesService(mr)
	mc := controllers.NewMoviesController(ms)

	route := router.Group("/movies")
	route.GET("/", mc.GetAll)
	route.GET("/:id", mc.GetById)
	route.POST("/", mc.Create)
	route.PATCH("/:id", mc.UpdateById)
}
