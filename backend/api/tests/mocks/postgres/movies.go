package mocks

import (
	"movies-api.paarkz/internal/domain/models"
	"movies-api.paarkz/internal/filters"
	"movies-api.paarkz/internal/repository"
	"time"
)

var mockMovie = models.Movie{
	ID:        1,
	CreatedAt: time.Now(),
	Title:     "Movie",
	Year:      2025,
	Runtime:   models.Runtime(122),
	Genres:    []string{"Movie", "Film"},
	Version:   1,
}

type MoviePostgres struct{}

func (m MoviePostgres) Insert(movie *models.Movie) error {
	return nil
}

func (m MoviePostgres) Get(id int) (*models.Movie, error) {
	switch id {
	case 1:
		return &mockMovie, nil
	default:
		return nil, repository.ErrRecordNotFound
	}
}

func (m MoviePostgres) Update(movie *models.Movie) error {
	if movie.ID == 1 && movie.Version == 1 {
		return nil
	} else {
		return repository.ErrRecordNotFound
	}
}

func (m MoviePostgres) Delete(id int) error {
	switch id {
	case 1:
		return nil
	default:
		return repository.ErrRecordNotFound
	}
}

func (m MoviePostgres) GetAll(title string, genres []string, dataFilters filters.Filters) ([]*models.Movie, filters.Metadata, error) {
	var movies []*models.Movie

	movies = append(movies, &mockMovie)

	metadata := filters.Metadata{
		CurrentPage:  1,
		PageSize:     20,
		FirstPage:    1,
		LastPage:     1,
		TotalRecords: 1,
	}

	return movies, metadata, nil
}
