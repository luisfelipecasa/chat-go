package usecase

import (
	"chat-go/model"
	"chat-go/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	repository repository.UserRepository
}

func NewUserUseCase(repo repository.UserRepository) UserUsecase {
	return UserUsecase{
		repository: repo,
	}
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (uu *UserUsecase) CreateUser(user model.User) (model.User, error) {

	hashPassword, err := hashPassword(user.Password)

	if err != nil {
		return model.User{}, err
	}

	user.Password = hashPassword

	userId, err := uu.repository.CreateUser(user)
	if err != nil {
		return model.User{}, err
	}

	user.ID = userId

	return user, nil
}
