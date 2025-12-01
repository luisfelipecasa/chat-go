package repository

import (
	"chat-go/model"
	"database/sql"
	"fmt"
)

type UserRepository struct {
	connection *sql.DB
}

func NewUserRepository(connection *sql.DB) UserRepository {
	return UserRepository{
		connection: connection,
	}
}

func (ur *UserRepository) CreateUser(user model.User) (int, error) {

	query, err := ur.connection.Prepare(`
    INSERT INTO users (name, email, password)
    VALUES (?, ?, ?)
	`)
	if err != nil {
		fmt.Println(err)
		return 0, err
	}

	result, err := query.Exec(user.Name, user.Email, user.Password)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	query.Close()
	return int(id), nil
}