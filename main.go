package main

import (
	"fmt"
	"log"

	"github.com/daberpro/koda-b10-backend/internals/configs"
	"github.com/daberpro/koda-b10-backend/internals/routers"
	"github.com/gin-gonic/gin"
)

func main() {

	dbconn, err := configs.DBConnection()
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
