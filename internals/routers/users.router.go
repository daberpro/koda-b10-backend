package routers

import (
	"github.com/daberpro/koda-b10-backend/internals/controllers"
	"github.com/gin-gonic/gin"
)

func InitUsersRouter(router *gin.Engine) {

	usersController := controllers.NewUserService()

	route := router.Group("/users")
	route.GET("/", usersController.GetAll)
	route.POST("/register", usersController.Create)
	route.POST("/login", usersController.Login)

}
