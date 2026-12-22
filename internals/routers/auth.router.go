package routers

import (
	"github.com/daberpro/koda-b10-backend/internals/controllers"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/daberpro/koda-b10-backend/internals/repositories"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
)

func InitAuthRouter(router *gin.Engine, tempData *[]models.User) {
	ur := repositories.NewUserRepositories(tempData)
	us := services.NewUserService(ur)
	ac := controllers.NewAuthController(us)

	route := router.Group("/auth")
	route.POST("/register", ac.Register)
	route.POST("/login", ac.Login)
}
