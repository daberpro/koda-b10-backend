package apierrors

import (
	"errors"
	"net/http"
)

var (
	ErrorMovieConflict     = &Error{Code: http.StatusConflict, Error: errors.New("Movie already added")}
	ErrorMovieFailedUpdate = &Error{Code: http.StatusConflict, Error: errors.New("Movie failed to update")}
	ErrorMovieInvalidId    = &Error{Code: http.StatusBadRequest, Error: errors.New("Invalid movie id")}
)
