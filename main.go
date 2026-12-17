package main

import (
	"context"
	"fmt"
	"log"

	"github.com/daberpro/koda-b10-backend/internals/routers"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	dbconn, err := dBConnection()
	if err != nil {
		log.Println(err.Error())
		return
	}
	defer dbconn.Close()

	router := gin.Default()
	routers.InitUsersRouter(router)
	routers.InitMovieRouters(router, dbconn)

	if err := router.Run("localhost:8080"); err != nil {
		fmt.Println(err.Error())
	}
}

func dBConnection() (*pgxpool.Pool, error) {
	url := "postgres://user:password@localhost:5432/db"
	return pgxpool.New(context.Background(), url)
}
