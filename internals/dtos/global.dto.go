package dtos

import "time"

type User struct {
	Name     string `json:"name" form:"name"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
}

type Response struct {
	Message string `json:"message"`
	Error   bool   `json:"error"`
	Data    any    `json:"data"`
}

type MovieBody struct {
	Title       *string    `db:"title" json:"title"`
	ReleaseDate *time.Time `db:"release_date" json:"releaseDate"`
	Rating      *float32   `db:"rating" json:"rating"`
	DirectorId  *int       `db:"id" json:"directorId"`
	GenreId     *int       `db:"id" json:"genreId"`
}

type CreationHeaderPermisson struct {
	Permisson string `header:"x-permission"`
}
