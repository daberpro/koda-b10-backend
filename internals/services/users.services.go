package services

import (
	"errors"
	"log"

	"github.com/daberpro/koda-b10-backend/internals/apierrors"
	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/repositories"
	"github.com/daberpro/koda-b10-backend/pkg/argon2hash"
)

type UserServices struct {
	ur *repositories.UserRepositories
}

func NewUserService(ur *repositories.UserRepositories) *UserServices {
	return &UserServices{ur: ur}
}

func (us *UserServices) GetAll() []dtos.UserResponseBody {
	urbs := make([]dtos.UserResponseBody, 0, 20)
	users := us.ur.GetAll()
	for _, user := range users {
		urbs = append(urbs, dtos.UserResponseBody{
			Name:  user.Name,
			Email: user.Email,
		})
	}
	return urbs
}

func (us *UserServices) GetByEmail(email string) (dtos.UserResponseBody, *apierrors.Error) {
	user, err := us.ur.GetByEmail(email)
	if err != nil {
		return dtos.UserResponseBody{}, err
	}
	urb := dtos.UserResponseBody{
		Name:  user.Name,
		Email: user.Email,
	}
	return urb, nil
}

func (us *UserServices) CreateNewUser(userBody dtos.UserRequestBody) *apierrors.Error {
	_, err := us.ur.GetByEmail(userBody.Email)
	if err != nil && errors.Is(err.Error, apierrors.ErrorUserNotFound.Error) {
		us.ur.Create(userBody)
		return nil
	}
	return apierrors.ErrorUserConflict
}

func (us *UserServices) ValidateCredential(userBody dtos.UserRequestBody) *apierrors.Error {
	user, err := us.ur.GetByEmail(userBody.Email)
	if err != nil && errors.Is(err.Error, apierrors.ErrorUserNotFound.Error) {
		return apierrors.ErrorUserNotFound
	} else if err != nil {
		log.Println(err.Error.Error())
		return err
	}

	a2hc := argon2hash.NewDefaultArgon2HashConfig()
	errA2hc := a2hc.Compare(user.Password, userBody.Password)
	if errA2hc != nil && errors.Is(errA2hc, argon2hash.ErrUnrecognizedPassword) {
		log.Println(errA2hc.Error())
		return apierrors.ErrorUserFailedValidate
	} else if errA2hc != nil {
		log.Println(errA2hc.Error())
		return apierrors.ErrorInternalServer
	}

	return nil
}

func (us *UserServices) UpdateByEmail(userBody dtos.UserRequestBody, email string) *apierrors.Error {
	return us.ur.UpdateByEmail(userBody, email)
}

func (us *UserServices) DeleteByEmail(email string) *apierrors.Error {
	return us.ur.DeleteByEmail(email)
}
