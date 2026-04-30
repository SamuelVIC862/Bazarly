package services

import "Bazarly/models"

var users = []models.User{}

func CreateUser(user models.User) models.User {
	users = append(users, user)
	return user
}

func Authenticate(email, password string) bool {
	for _, u := range users {
		if u.Email == email && u.Password == password {
			return true
		}
	}
	return false
}

func GetAllUsers() []models.User {
	return users
}
