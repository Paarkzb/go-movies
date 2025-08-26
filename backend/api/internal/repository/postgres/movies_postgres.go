package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/lib/pq"
	"movies-api.paarkz/internal/domain/models"
	"movies-api.paarkz/internal/filters"
	"movies-api.paarkz/internal/repository"
	"time"
)

type MoviePostgres struct {
	db *sql.DB
}

func NewMoviePostgres(db *sql.DB) MoviePostgres {
	return MoviePostgres{
		db: db,
	}
}

// Insert accept pointer to a movie struct, which should contain the data for the new record.
func (m MoviePostgres) Insert(movie *models.Movie) error {
	const op = "MoviePostgres.Insert"

	query := `
		INSERT INTO movies(title, year, runtime, genres)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, version`

	args := []any{movie.Title, movie.Year, movie.Runtime, pq.Array(movie.Genres)}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&movie.ID, &movie.CreatedAt, &movie.Version)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (m MoviePostgres) Get(id int) (*models.Movie, error) {
	const op = "MoviePostgres.Get"

	if id < 1 {
		return nil, fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
	}

	query := `SELECT id, created_at, title, year, runtime, genres, version
		FROM movies
		WHERE id = $1`

	var movie models.Movie

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, id).Scan(
		&movie.ID,
		&movie.CreatedAt,
		&movie.Title,
		&movie.Year,
		&movie.Runtime,
		pq.Array(&movie.Genres),
		&movie.Version,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
		default:
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return &movie, nil
}

func (m MoviePostgres) Update(movie *models.Movie) error {
	const op = "MoviePostgres.Update"

	query := `
		UPDATE movies
		SET title = $1, year = $2, runtime = $3, genres = $4, version = version + 1
		WHERE id = $5 AND version = $6
		RETURNING version`

	args := []any{
		movie.Title,
		movie.Year,
		movie.Runtime,
		pq.Array(movie.Genres),
		movie.ID,
		movie.Version,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := m.db.QueryRowContext(ctx, query, args...).Scan(&movie.Version)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
		default:
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	return nil
}

func (m MoviePostgres) Delete(id int) error {
	const op = "MoviePostgres.Delete"

	if id < 1 {
		return fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
	}

	query := `DELETE FROM movies WHERE id = $1`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	result, err := m.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("%s: %w", op, repository.ErrRecordNotFound)
	}

	return nil
}

func (m MoviePostgres) GetAll(title string, genres []string, dataFilters filters.Filters) ([]*models.Movie, filters.Metadata, error) {
	const op = "MoviePostgres.GetAll"

	query := fmt.Sprintf(`
		SELECT count(*) OVER (), id, created_at, title, year, runtime, genres, version
		FROM movies
		WHERE (to_tsvector('simple', title) @@ plainto_tsquery('simple', $1) OR $1 = '')
		AND (genres @> $2 OR $2 = '{}')
		ORDER BY %s %s, id ASC
		LIMIT $3 OFFSET $4`, dataFilters.SortColumn(), dataFilters.SortDirection())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	rows, err := m.db.QueryContext(ctx, query, title, pq.Array(genres), dataFilters.Limit(), dataFilters.Offset())
	if err != nil {
		return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		_ = rows.Close()
	}()

	totalRecords := 0
	var movies []*models.Movie

	for rows.Next() {
		var movie models.Movie

		err := rows.Scan(
			&totalRecords,
			&movie.ID,
			&movie.CreatedAt,
			&movie.Title,
			&movie.Year,
			&movie.Runtime,
			pq.Array(&movie.Genres),
			&movie.Version,
		)
		if err != nil {
			return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
		}

		movies = append(movies, &movie)
	}

	if err = rows.Err(); err != nil {
		return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
	}

	metadata := dataFilters.CalculateMetadata(totalRecords)

	return movies, metadata, nil
}
