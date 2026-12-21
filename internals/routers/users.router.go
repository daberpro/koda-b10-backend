package routers

import (
	"github.com/daberpro/koda-b10-backend/internals/controllers"
	"github.com/daberpro/koda-b10-backend/internals/middlewares"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/daberpro/koda-b10-backend/internals/repositories"
	"github.com/daberpro/koda-b10-backend/internals/services"
	"github.com/gin-gonic/gin"
)

func InitUsersRouter(router *gin.Engine) {

	tempData := make([]models.User, 0, 20)
	ur := repositories.NewUserRepositories(tempData)
	us := services.NewUserService(ur)
	uc := controllers.NewUserService(us)

	route := router.Group("/users")
	route.Use(middlewares.AuthUser)
	route.GET("/", uc.GetAll)
	route.GET("/:email", uc.GetByEmail)
	route.PATCH("/:email", uc.UpdateByEmail)
	route.DELETE("/:email", uc.DeleteByEmail)
	route.POST("/register", uc.Register)
	route.POST("/login", uc.Login)

}
