package usecase

import "chat-go/model"
import "chat-go/repository"

type UserUsecase struct {
	repository repository.UserRepository
}

func NewUserUseCase(repo repository.UserRepository) UserUsecase {
	return UserUsecase{
		repository: repo,
	}
}

func (uu *UserUsecase) CreateUser(user model.User) (model.User, error){
	productId, err := uu.repository.CreateUser(user)
	if err != nil {
		return model.User{}, err
	}

	user.ID = productId

	return user, nil
}