package model

//o entre crase diz qual sera o nome retornado na requisição
type User struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Email string `json:"email"`
	Password string `json:"password"`
}