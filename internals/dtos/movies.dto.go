package dtos

import "time"

type MoviesSearchParams struct {
	Title *string
	Genre *string
}

type MovieRequestBody struct {
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"releaseDate"`
	Rating      float32   `json:"rating"`
	DirectorId  int       `json:"directorId"`
	GenreId     int       `json:"genreId"`
}

type Director struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type Movies struct {
	Id          int       `json:"id"`
	Title       string    `json:"title"`
	ReleaseDate time.Time `json:"releaseDate"`
	Rating      float32   `json:"rating"`
}

type Genre struct {
	Name string `json:"name"`
}

type MovieResponseBody struct {
	Movies
	Director Director `json:"director"`
	Genre    Genre    `json:"genre"`
}

func NewMoviesSearchParams() *MoviesSearchParams {
	return &MoviesSearchParams{}
}
