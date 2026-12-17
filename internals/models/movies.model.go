package models

import "time"

type Director struct {
	DirectorId        int    `db:"id" json:"directorId,omitempty"`
	DirectorFirstName string `db:"first_name" json:"director_first_name"`
	DirectorLastName  string `db:"last_name" json:"director_last_name"`
}

type Movies struct {
	MovieId     int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	ReleaseDate time.Time `db:"release_date" json:"releaseDate"`
	Rating      float32   `db:"rating" json:"rating"`
}

type Genre struct {
	GenreId   int    `db:"id" json:"genreId,omitempty"`
	GenreName string `db:"name" json:"genreName"`
}

type MoviesWithDirectorAndGenre struct {
	Director
	Movies
	Genre
}
