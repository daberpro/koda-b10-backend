package middlewares

import (
	"net/http"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/gin-gonic/gin"
)

func AuthUser(ctx *gin.Context) {
	token := ctx.GetHeader("Authorization")
	if token != "hello" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, dtos.Response{
			Message: "Unauthorized please login",
		})
		return
	}
	ctx.Next()
}
