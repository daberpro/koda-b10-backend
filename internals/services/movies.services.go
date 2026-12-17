package services

import (
	"context"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/daberpro/koda-b10-backend/internals/repositories"
)

type MoviesService struct {
	repo *repositories.MoviesRepositories
}

func NewMoviesService(repo *repositories.MoviesRepositories) *MoviesService {
	return &MoviesService{
		repo: repo,
	}
}

func (ms *MoviesService) GetAll(ctx context.Context, title string, genre string) ([]models.MoviesWithDirectorAndGenre, error) {
	searchParams := dtos.NewMoviesSearchParams()
	if title != "" {
		searchParams.Title = &title
	}
	if genre != "" {
		searchParams.Genre = &genre
	}
	return ms.repo.GetAll(ctx, searchParams)
}

func (ms *MoviesService) GetById(ctx context.Context, id int) (models.MoviesWithDirectorAndGenre, error) {
	return ms.repo.GetById(ctx, id)
}

func (ms *MoviesService) Create(ctx context.Context, movieBody dtos.MovieBody) (affectedRows int64, err error) {
	affectedRows, err = ms.repo.Create(ctx, movieBody)
	return
}

func (ms *MoviesService) UpdateById(ctx context.Context, movieBody dtos.MovieBody, id int) (affectedRows int64, err error) {
	affectedRows, err = ms.repo.UpdateById(ctx, movieBody, id)
	return
}
