package repositories

import (
	"context"
	"errors"

	"github.com/daberpro/koda-b10-backend/internals/dtos"
	"github.com/daberpro/koda-b10-backend/internals/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MoviesRepositories struct {
	dbconn *pgxpool.Pool
}

func NewMoviesRepositories(dbconn *pgxpool.Pool) *MoviesRepositories {
	return &MoviesRepositories{
		dbconn: dbconn,
	}
}

func (mr *MoviesRepositories) GetAll(ctx context.Context, searchParams *dtos.MoviesSearchParams) (moviesWithDirectorAndGenre []models.MoviesWithDirectorAndGenre, err error) {
	query := `
		SELECT m.id, m.title, m.release_date, m.rating, d.first_name, d.last_name, g.name 
		FROM movies m
		JOIN directors d ON m.director_id = d.id
		JOIN genres g ON m.genre_id = g.id
		WHERE 
		($1::text IS NULL OR lower(m.title) LIKE '%'|| lower($1) || '%') AND 
		($2::text IS NULL OR lower(g.name) LIKE '%'|| lower($2) || '%')
		LIMIT 20
	`
	rows, err := mr.dbconn.Query(
		ctx,
		query,
		searchParams.Title,
		searchParams.Genre,
	)

	if err != nil {
		return []models.MoviesWithDirectorAndGenre{}, errors.New("internal server error")
	}

	var mdg models.MoviesWithDirectorAndGenre
	mdgs := make([]models.MoviesWithDirectorAndGenre, 0, 20)
	for rows.Next() {
		if err := rows.Scan(
			&mdg.MovieId,
			&mdg.Title,
			&mdg.ReleaseDate,
			&mdg.Rating,
			&mdg.DirectorFirstName,
			&mdg.DirectorLastName,
			&mdg.GenreName,
		); err != nil {
			return []models.MoviesWithDirectorAndGenre{}, errors.New("internal server error")
		}
		mdgs = append(mdgs, mdg)
	}

	return mdgs, nil

}

func (mr *MoviesRepositories) GetById(ctx context.Context, id int) (movieWithDirectorAndGenre models.MoviesWithDirectorAndGenre, err error) {
	var mdg models.MoviesWithDirectorAndGenre
	query := `
		SELECT m.id, m.title, m.release_date, m.rating, d.first_name, d.last_name, g.name 
		FROM movies m
		JOIN directors d ON m.director_id = d.id
		JOIN genres g ON m.genre_id = g.id
		WHERE m.id = $1
	`
	row := mr.dbconn.QueryRow(ctx, query, id)
	if err := row.Scan(
		&mdg.MovieId,
		&mdg.Title,
		&mdg.ReleaseDate,
		&mdg.Rating,
		&mdg.DirectorFirstName,
		&mdg.DirectorLastName,
		&mdg.GenreName,
	); err != nil {
		return models.MoviesWithDirectorAndGenre{}, errors.New("internal server error")
	}

	return mdg, nil
}

func (mr *MoviesRepositories) Create(ctx context.Context, movieBody dtos.MovieBody) (affectedRows int64, err error) {
	query := `
		INSERT INTO movies (title,release_date,rating,director_id,genre_id)
		VALUES ($1,$2,$3,$4,$5);
	`
	tag, err := mr.dbconn.Exec(
		ctx,
		query,
		movieBody.Title,
		movieBody.ReleaseDate,
		movieBody.Rating,
		movieBody.DirectorId,
		movieBody.GenreId,
	)

	if err != nil {
		return 0, errors.New("internal server error")
	}

	return tag.RowsAffected(), nil
}

func (mr *MoviesRepositories) UpdateById(ctx context.Context, movieBody dtos.MovieBody, id int) (affectedRows int64, err error) {

	sql := `
			UPDATE movies 
			SET 
				title = COALESCE($1,title),
				release_date = COALESCE($2,release_date),
				rating = COALESCE($3,rating),
				director_id = COALESCE($4,director_id),
				genre_id = COALESCE($5,genre_id)
			WHERE id = $6
			RETURNING id
		`
	tag, err := mr.dbconn.Exec(
		ctx,
		sql,
		movieBody.Title,
		movieBody.ReleaseDate,
		movieBody.Rating,
		movieBody.DirectorId,
		movieBody.GenreId,
		id,
	)
	if err != nil {
		return 0, errors.New("internal server error")
	}

	return tag.RowsAffected(), nil

}
