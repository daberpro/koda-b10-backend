package repositories

import (
	"context"
	"log"

	"github.com/daberpro/koda-b10-backend/internals/apierrors"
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

func (mr *MoviesRepositories) GetAll(ctx context.Context, searchParams *dtos.MoviesSearchParams) (moviesWithDirectorAndGenre []models.MoviesWithDirectorAndGenre, er *apierrors.Error) {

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
		log.Println(err.Error())
		return []models.MoviesWithDirectorAndGenre{}, apierrors.ErrorInternalServer
	}
	defer rows.Close()

	var mdg models.MoviesWithDirectorAndGenre
	mdgs := make([]models.MoviesWithDirectorAndGenre, 0, 20)
	for rows.Next() {
		if err := rows.Scan(
			&mdg.Id,
			&mdg.Title,
			&mdg.ReleaseDate,
			&mdg.Rating,
			&mdg.Director.FirstName,
			&mdg.Director.LastName,
			&mdg.Genre.Name,
		); err != nil {
			log.Println(err.Error())
			return []models.MoviesWithDirectorAndGenre{}, apierrors.ErrorInternalServer
		}
		mdgs = append(mdgs, mdg)
	}

	return mdgs, nil

}

func (mr *MoviesRepositories) GetById(ctx context.Context, id int) (movieWithDirectorAndGenre models.MoviesWithDirectorAndGenre, er *apierrors.Error) {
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
		&mdg.Id,
		&mdg.Title,
		&mdg.ReleaseDate,
		&mdg.Rating,
		&mdg.Director.FirstName,
		&mdg.Director.LastName,
		&mdg.Genre.Name,
	); err != nil {
		log.Println(err.Error())
		return models.MoviesWithDirectorAndGenre{}, apierrors.ErrorInternalServer
	}

	return mdg, nil
}

func (mr *MoviesRepositories) Create(ctx context.Context, movieBody dtos.MovieRequestBody) (affectedRows int64, er *apierrors.Error) {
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
		log.Println(err.Error())
		return 0, apierrors.ErrorInternalServer
	}

	return tag.RowsAffected(), nil
}

func (mr *MoviesRepositories) UpdateById(ctx context.Context, movieBody dtos.MovieRequestBody, id int) (affectedRows int64, er *apierrors.Error) {

	sql := `
			UPDATE movies
			SET
				title = COALESCE($1,title),
				release_date = COALESCE($2,release_date),
				rating = COALESCE($3,rating),
				director_id = COALESCE($4,director_id),
				genre_id = COALESCE($5,genre_id)
			WHERE id = $6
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
		log.Println(err.Error())
		return 0, apierrors.ErrorInternalServer
	}

	return tag.RowsAffected(), nil

}
