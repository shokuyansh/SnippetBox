package mocks

import (
	"time"

	"snippetbox.shokuya.net/internal/models"
)

var mockUser = &models.User{
	ID:             1,
	Name:           "ansh",
	Email:          "a@example.com",
	HashedPassword: []byte(""),
	Created:        time.Now(),
}

type UserModel struct {
}

func (m *UserModel) Insert(name, email, password string) error {
	if email == "dupe@example.com" {
		return models.ErrDuplicateEmail
	} else {
		return nil
	}
}

func (m *UserModel) Authenticate(email, password string) (int, error) {
	if email == "alice@example.com" && password == "pa$$word" {
		return 1, nil
	} else {
		return 0, models.ErrInvalidCredentials
	}
}

func (m *UserModel) Exists(id int) (bool, error) {
	if id == 1 {
		return true, nil
	} else {
		return false, nil
	}
}

func (m *UserModel) Get(id int) (*models.User, error) {
	if id == 1 {
		return mockUser, nil
	}
	return nil, models.ErrNoRecord
}

func (m *UserModel) PasswordUpdate(id int, currentPassword, newPassword string) error {
	return nil
}
