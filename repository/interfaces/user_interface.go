package interfaces

import model "fudr/model/user"

type UserInterface interface {
	CreateUser(model.UserModel) (string, error)
	GetUserByID(string) (model.UserModel, error)
	GetAllUsers() ([]model.UserModel, error)
	UpdateUserByID(string, model.UserModel) (bool, error)
	DeleteUserByID(string) (bool, error)
	DeleteAllUsers() (int, error)
}
