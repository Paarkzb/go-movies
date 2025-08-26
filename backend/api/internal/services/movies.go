package services

import (
	"errors"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log/slog"
	"movies-api.paarkz/internal/domain/models"
	"movies-api.paarkz/internal/filters"
	"movies-api.paarkz/internal/repository"
	redisCache "movies-api.paarkz/internal/repository/redis"
	"time"
)

type MovieProvider interface {
	Insert(movie *models.Movie) error
	Get(id int) (*models.Movie, error)
	Update(movie *models.Movie) error
	Delete(id int) error
	GetAll(title string, genres []string, filters filters.Filters) ([]*models.Movie, filters.Metadata, error)
}

type CacheProvider interface {
	SetMovie(key string, movie *models.Movie, ttl time.Duration) error
	GetMovie(key string) (*models.Movie, error)
	SetMovies(key string, movies []*models.Movie, metadata filters.Metadata, ttl time.Duration) error
	GetMovies(key string) ([]*models.Movie, filters.Metadata, error)
	DeleteCache(key string) error
	CacheIncrement(key string, ttl time.Duration) (int64, error)
	TrackQueryPopularity(key string) (bool, error)
}

type MoviesService struct {
	log           *slog.Logger
	movieProvider MovieProvider
	cacheProvider CacheProvider
}

func NewMovieService(log *slog.Logger, movieProvider MovieProvider, cacheProvider CacheProvider) *MoviesService {
	return &MoviesService{
		log:           log,
		movieProvider: movieProvider,
		cacheProvider: cacheProvider,
	}
}

func (s *MoviesService) Insert(movie *models.Movie) error {
	const op = "MoviesService.Insert"

	log := s.log.With(
		slog.String("op", op),
		slog.Int("movie_id", movie.ID),
	)

	log.Info("Inserting movie")

	err := s.movieProvider.Insert(movie)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Movie inserted")

	return nil
}
func (s *MoviesService) Get(id int) (*models.Movie, error) {
	const op = "MoviesService.Get"

	log := s.log.With(
		slog.String("op", op),
		slog.Int("movie_id", id),
	)

	log.Info("Receiving movie")

	cacheKey := fmt.Sprintf("movie_%d", id)
	isPopular, err := s.cacheProvider.TrackQueryPopularity(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	var ttl time.Duration
	if isPopular {
		ttl = repository.CACHE_POPULAR_QUERY_TTL
	} else {
		ttl = repository.CACHE_DEFAULT_TTL
	}

	movie, err := s.cacheProvider.GetMovie(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	if movie == nil {
		movie, err = s.movieProvider.Get(id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		err = s.cacheProvider.SetMovie(cacheKey, movie, ttl)
		if err != nil {
			log.Error("Cache error", "error", err)
		}
	}

	log.Info("Movie found")

	return movie, nil
}
func (s *MoviesService) Update(movie *models.Movie) error {
	const op = "MoviesService.Update"

	log := s.log.With(
		slog.String("op", op),
		slog.Int("movie_id", movie.ID),
	)

	log.Info("Updating movie")

	err := s.movieProvider.Update(movie)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Movie updated")

	return nil
}
func (s *MoviesService) Delete(id int) error {
	const op = "MoviesService.Delete"

	log := s.log.With(
		slog.String("op", op),
		slog.Int("movie_id", id),
	)

	log.Info("Deleting movie")

	err := s.movieProvider.Delete(id)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Movie deleted")

	return nil
}
func (s *MoviesService) GetAll(title string, genres []string, dataFilters filters.Filters) ([]*models.Movie, filters.Metadata, error) {
	const op = "MoviesService.GetAll"

	log := s.log.With(
		slog.String("op", op),
	)

	log.Info("Receiving all movies", "title", title, "genres", genres, "dataFilters", dataFilters)

	if dataFilters.Page > repository.CACHE_MAX_CACHED_PAGE {
		movies, metadata, err := s.movieProvider.GetAll(title, genres, dataFilters)
		if err != nil {
			return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
		}

		return movies, metadata, nil
	}

	cacheKey := redisCache.GenerateMoviesCacheKey(title, genres, dataFilters)

	isPopular, err := s.cacheProvider.TrackQueryPopularity(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	var ttl time.Duration
	if isPopular {
		ttl = repository.CACHE_POPULAR_QUERY_TTL
	} else {
		ttl = repository.CACHE_DEFAULT_TTL
	}

	movies, metadata, err := s.cacheProvider.GetMovies(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	if len(movies) == 0 {
		movies, metadata, err = s.movieProvider.GetAll(title, genres, dataFilters)
		if err != nil {
			return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
		}

		err = s.cacheProvider.SetMovies(cacheKey, movies, metadata, ttl)
		if err != nil {
			log.Error("Cache error", "error", err)
		}
	}

	log.Info("Movies received")

	return movies, metadata, nil
}
