package dtos

type MoviesSearchParams struct {
	Title *string
	Genre *string
}

func NewMoviesSearchParams() *MoviesSearchParams {
	return &MoviesSearchParams{}
}
