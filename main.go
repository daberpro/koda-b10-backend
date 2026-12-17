package main

import (
	"fmt"
	"log"
	"net/http"
	"regexp"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Name     string `json:"name" form:"name"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

func main() {

	users := make([]User, 0, 10)
	app := gin.Default()

	mailRegex := regexp.MustCompile(`(?i)(?:[a-z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+(?:\.[a-z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]+)*|"(?:[\x01-\x08\x0b\x0c\x0e-\x1f\x21\x23-\x5b\x5d-\x7f]|\\[\x01-\x09\x0b\x0c\x0e-\x7f])*")@(?:(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]*[a-z0-9])?|\[(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?|[a-z0-9-]*[a-z0-9]:(?:[\x01-\x08\x0b\x0c\x0e-\x1f\x21-\x5a\x53-\x7f]|\\[\x01-\x09\x0b\x0c\x0e-\x7f])+)\])`)

	app.GET("/users", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"users": users,
		})
	})

	// Rgeister user with json
	app.POST("/users/register", func(ctx *gin.Context) {
		var user User
		if err := ctx.ShouldBindBodyWith(&user, binding.JSON); err != nil {
			log.Println(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
				"success": false,
			})
			return
		}

		if !mailRegex.MatchString(user.Email) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "register failed, email invalid",
				"success": false,
			})
			return
		}

		userIndexFound := slices.IndexFunc(users, func(u User) bool {
			return u.Email == user.Email
		})

		if userIndexFound < 0 {
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 10)
			user.Password = string(hashedPassword)
			users = append(users, user)
			ctx.JSON(http.StatusOK, gin.H{
				"message": "register success",
				"success": true,
			})
			return
		}
		ctx.JSON(http.StatusConflict, gin.H{
			"message": "register failed, email already used",
			"success": false,
		})

	})

	// login with form
	app.POST("/users/login", func(ctx *gin.Context) {
		var user User
		if err := ctx.ShouldBindWith(&user, binding.Form); err != nil {
			log.Println(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
				"success": false,
			})
			return
		}

		userIndexFound := slices.IndexFunc(users, func(u User) bool {
			return u.Email == user.Email && bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(user.Password)) == nil
		})

		if userIndexFound < 0 {
			ctx.JSON(http.StatusNotFound, gin.H{
				"message": "email or password might be wrong",
				"success": false,
			})
			return
		}

		if !mailRegex.MatchString(user.Email) {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "login failed, email invalid",
				"success": false,
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"message": "login success",
			"success": true,
		})
	})

	if err := app.Run("localhost:8080"); err != nil {
		fmt.Println(err.Error())
	}
}
