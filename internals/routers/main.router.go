package routers

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouters(router *gin.Engine, dbconn *pgxpool.Pool) {

	InitMovieRouters(router, dbconn)
	InitUsersRouter(router)

}
