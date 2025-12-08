package main

import (
	"chat-go/controller"
	"chat-go/db"
	"chat-go/repository"
	"chat-go/usecase"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	dbConnection, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	//camada de repository
	UserRepository := repository.NewUserRepository(dbConnection)
	//camada usecase
	UserUseCase := usecase.NewUserUseCase(UserRepository)
	//camada de controllers
	UserController := controller.NewUserController(UserUseCase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.POST("/users", UserController.CreateUser)
	server.POST("/login", UserController.Login)

	server.Run(":8000")
}