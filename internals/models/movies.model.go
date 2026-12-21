package models

import "time"

type Director struct {
	Id        int    `db:"id" json:"directorId,omitempty"`
	FirstName string `db:"first_name" json:"director_first_name"`
	LastName  string `db:"last_name" json:"director_last_name"`
}

type Movies struct {
	Id          int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	ReleaseDate time.Time `db:"release_date" json:"releaseDate"`
	Rating      float32   `db:"rating" json:"rating"`
}

type Genre struct {
	Id   int    `db:"id" json:"genreId,omitempty"`
	Name string `db:"name" json:"genreName"`
}

type MoviesWithDirectorAndGenre struct {
	Movies
	Director Director
	Genre    Genre
}

func NewDefaultMoviesWithDirectorAndGenre() MoviesWithDirectorAndGenre {
	return MoviesWithDirectorAndGenre{}
}
