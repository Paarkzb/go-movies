package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
	"movies-s3client.paarkz/internal/domain/models"
)

type FilePostgres struct {
	db *sql.DB
}

func NewFilePostgres(db *sql.DB) FilePostgres {
	return FilePostgres{db: db}
}

func (r FilePostgres) SaveFileMetadata(fileMetadata *models.FileMetadata) error {
	const op = "FilePostgres.SaveFileMetadata"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	query := `
		INSERT INTO files_metadata(rf_movie_id, type, url, original_name, size, mime_type, error) 
		VALUES($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`

	args := []any{fileMetadata.RfMoviesID, fileMetadata.Type, fileMetadata.Url, fileMetadata.OriginalName,
		fileMetadata.Size, fileMetadata.MimeType, fileMetadata.Error}

	err = tx.QueryRowContext(ctx, query, args...).Scan(&fileMetadata.ID, &fileMetadata.CreatedAt)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if fileMetadata.Type == "video" || fileMetadata.Type == "trailer" {
		query = `
			INSERT INTO video_info(rf_file_metadata_id, resolution, duration) 
			VALUES($1, $2, $3)
		`

		args = []any{fileMetadata.ID, fileMetadata.Resolution, fileMetadata.Duration}

		_, err = tx.ExecContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r FilePostgres) GetPathsForMovie(id int) ([]models.FilePath, error) {
	const op = "FilePostgres.GetPathsForMovie"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT type, url
		FROM files_metadata
		WHERE rf_movie_id = $1
		AND error IS NULL
	`

	rows, err := r.db.QueryContext(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var paths []models.FilePath
	for rows.Next() {
		var path models.FilePath
		if err := rows.Scan(&path.Type, &path.Url); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		paths = append(paths, path)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return paths, nil

}

func (r FilePostgres) GetPathsForMovies(ids []int64) (map[int64][]models.FilePath, error) {
	const op = "FilePostgres.GetPathsForMovies"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `
		SELECT rf_movie_id, type, path
		FROM files_metadata
		WHERE rf_movie_id in $1
		AND error IS NULL
	`

	rows, err := r.db.QueryContext(ctx, query, pq.Array(ids))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var filePaths map[int64][]models.FilePath

	for _, id := range ids {
		filePaths[id] = make([]models.FilePath, 0, 10)
	}

	for rows.Next() {
		var path models.FilePath
		var id int64

		if err := rows.Scan(&id, &path.Type, &path.Url); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		filePaths[id] = append(filePaths[id], path)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return filePaths, nil

}
