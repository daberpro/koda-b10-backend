package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorUserNotFound       = &Error{Code: http.StatusNotFound, Error: errors.New("User not found")}
	ErrorUserConflict       = &Error{Code: http.StatusConflict, Error: errors.New("Email already used")}
	ErrorUserFailedValidate = &Error{Code: http.StatusUnauthorized, Error: errors.New("Password or email might be wrong")}
)
