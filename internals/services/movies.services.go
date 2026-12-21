package services

import (
	"context"

	"github.com/daberpro/koda-b10-backend/internals/apierrors"
	"github.com/daberpro/koda-b10-backend/internals/dtos"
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

func (ms *MoviesService) GetAll(ctx context.Context, searchParams *dtos.MoviesSearchParams) (mresb []dtos.MovieResponseBody, er *apierrors.Error) {
	mresb = make([]dtos.MovieResponseBody, 20)
	mdgs, er := ms.repo.GetAll(ctx, searchParams)
	if er != nil {
		return
	}
	for _, mmdg := range mdgs {
		mdg := dtos.MovieResponseBody{}
		mdg.Id = mmdg.Id
		mdg.Title = mmdg.Title
		mdg.Rating = mmdg.Rating
		mdg.ReleaseDate = mmdg.ReleaseDate
		mdg.Director.FirstName = mmdg.Director.FirstName
		mdg.Director.LastName = mmdg.Director.LastName
		mdg.Genre.Name = mmdg.Genre.Name
		mresb = append(mresb, mdg)
	}
	return
}

func (ms *MoviesService) GetById(ctx context.Context, id int) (mresb dtos.MovieResponseBody, er *apierrors.Error) {
	mmdg, er := ms.repo.GetById(ctx, id)
	mresb = dtos.MovieResponseBody{}
	if er != nil {
		return
	}
	mresb.Id = mmdg.Id
	mresb.Title = mmdg.Title
	mresb.Rating = mmdg.Rating
	mresb.ReleaseDate = mmdg.ReleaseDate
	mresb.Director.FirstName = mmdg.Director.FirstName
	mresb.Director.LastName = mmdg.Director.LastName
	mresb.Genre.Name = mmdg.Genre.Name
	return
}

func (ms *MoviesService) Create(ctx context.Context, movieBody dtos.MovieRequestBody) *apierrors.Error {
	affectedRows, er := ms.repo.Create(ctx, movieBody)
	if er != nil {
		return er
	}
	if affectedRows == 0 {
		return apierrors.ErrorMovieConflict
	}
	return nil
}

func (ms *MoviesService) UpdateById(ctx context.Context, movieBody dtos.MovieRequestBody, id int) *apierrors.Error {
	affectedRows, er := ms.repo.UpdateById(ctx, movieBody, id)
	if er != nil {
		return er
	}
	if affectedRows == 0 {
		return apierrors.ErrorMovieFailedUpdate
	}
	return nil
}
