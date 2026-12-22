package repositories

import (
	"slices"
	"time"

	"github.com/daberpro/koda-b10-backend/internals/apierrors"
	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/daberpro/koda-b10-backend/pkg/argon2hash"
)

type UserRepositories struct {
	users *[]models.User
}

func NewUserRepositories(users *[]models.User) *UserRepositories {
	return &UserRepositories{users: users}
}

func (ur *UserRepositories) GetAll() []models.User {
	return *ur.users
}

func (ur *UserRepositories) GetByEmail(email string) (models.User, *apierrors.Error) {
	foundIndex := slices.IndexFunc(*ur.users, func(user models.User) bool {
		return user.Email == email
	})
	if foundIndex != -1 {
		return (*ur.users)[foundIndex], nil
	}
	return models.User{}, apierrors.ErrorUserNotFound
}

func (ur *UserRepositories) Create(userBody dtos.UserRequestBody) {
	a2hc := argon2hash.NewDefaultArgon2HashConfig()
	*ur.users = append(*ur.users, models.User{
		Name:      userBody.Name,
		Email:     userBody.Email,
		Password:  a2hc.Hash(userBody.Password),
		CreatedAt: time.Now(),
		UpdatedAt: nil,
	})
}

func (ur *UserRepositories) UpdateByEmail(userBody dtos.UserRequestBody, email string) *apierrors.Error {
	foundIndex := slices.IndexFunc(*ur.users, func(user models.User) bool {
		return user.Email == email
	})
	if foundIndex == -1 {
		return apierrors.ErrorUserNotFound
	}

	user := &(*ur.users)[foundIndex]
	if userBody.Name != "" && userBody.Name != user.Name {
		user.Name = userBody.Name
	}

	return nil
}

func (ur *UserRepositories) DeleteByEmail(email string) *apierrors.Error {
	lenBefore := len(*ur.users)
	*ur.users = slices.DeleteFunc(*ur.users, func(user models.User) bool {
		return user.Email == email
	})
	if lenBefore == len(*ur.users) {
		return apierrors.ErrorUserNotFound
	}
	return nil
}
