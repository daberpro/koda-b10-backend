package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorUserNotFound = &Error{Code: http.StatusNotFound, Error: errors.New("User not found")}
)
