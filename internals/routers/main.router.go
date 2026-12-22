package routers

import (
	"github.com/daberpro/koda-b10-backend/internals/middlewares"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouters(router *gin.Engine, dbconn *pgxpool.Pool) {

	tempData := make([]models.User, 0, 20)

	router.Use(middlewares.CorsMiddlewareBuilder([]string{
		"http://localhost:5173",
	}))
	InitMovieRouters(router, dbconn)
	InitUsersRouter(router, &tempData)
	InitAuthRouter(router, &tempData)

}
