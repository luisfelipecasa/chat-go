package controller

import (
	"chat-go/model"
	"chat-go/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	UserUsecase usecase.UserUsecase
}

// permite a função ser chamada
func NewUserController(usecase usecase.UserUsecase) UserController {
	return UserController{
		UserUsecase: usecase,
	}
}

func (u *UserController) CreateUser(ctx *gin.Context) {

	var user model.User
	err := ctx.BindJSON(&user)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, err)
		return
	}

	insertedUser, err := u.UserUsecase.CreateUser(user)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, err)
		return
	}

	ctx.JSON(http.StatusCreated, insertedUser)
}