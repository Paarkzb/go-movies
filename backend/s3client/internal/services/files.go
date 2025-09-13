package services

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"movies-s3client.paarkz/internal/domain/models"
	"movies-s3client.paarkz/internal/repository"

	redisCache "movies-s3client.paarkz/internal/repository/redis"
)

type FileProvider interface {
	SaveFileMetadata(fileMetadata *models.FileMetadata) error
	GetPathsForMovie(id int) ([]models.FilePath, error)
	GetPathsForMovies(ids []int64) (map[int64][]models.FilePath, error)
}

type CacheProvider interface {
	SetMovieFilesPath(key string, filesPath []models.FilePath, ttl time.Duration) error
	GetMovieFilesPath(key string) ([]models.FilePath, error)
	SetMoviesFilesPath(key string, moviesFilesPath map[int64][]models.FilePath, ttl time.Duration) error
	GetMoviesFilesPath(key string) (map[int64][]models.FilePath, error)
	DeleteCache(key string) error
	CacheIncrement(key string, ttl time.Duration) (int64, error)
	TrackQueryPopularity(key string) (bool, error)
}

type FilesService struct {
	log                  *slog.Logger
	fileMetadataProvider FileProvider
	cacheProvider        CacheProvider
}

func NewFilesMetadataService(log *slog.Logger, fileMetadataProvider FileProvider, cacheProvider CacheProvider) *FilesService {
	return &FilesService{
		log:                  log,
		fileMetadataProvider: fileMetadataProvider,
		cacheProvider:        cacheProvider,
	}
}

func (s *FilesService) SaveFileMetadata(fileMetadata *models.FileMetadata) error {
	const op = "FilesService.SaveFileMetadata"

	log := s.log.With(slog.String("op", op))

	log.Info("Saving file metadata", "metadata", fileMetadata)

	err := s.fileMetadataProvider.SaveFileMetadata(fileMetadata)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	log.Info("File saved")

	return nil
}

func (s *FilesService) GetPathsForMovie(id int) ([]models.FilePath, error) {
	const op = "FilesService.GetPathsForMovie"

	log := s.log.With(slog.String("op", op))

	log.Info("Getting paths for movie", "id", id)

	cacheKey := fmt.Sprintf("files_%d", id)
	isPopular, err := s.cacheProvider.TrackQueryPopularity(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	filesPath, err := s.cacheProvider.GetMovieFilesPath(cacheKey)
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

	if filesPath == nil {
		filesPath, err := s.fileMetadataProvider.GetPathsForMovie(id)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		err = s.cacheProvider.SetMovieFilesPath(cacheKey, filesPath, ttl)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return filesPath, nil
}

func (s *FilesService) GetPathsForMovies(ids []int64) (map[int64][]models.FilePath, error) {
	const op = "FilesService.GetPathsForMovies"

	log := s.log.With(slog.String("op", op))

	log.Info("Getting paths for movies", "ids", ids)

	cacheKey := redisCache.GenerateFilesCacheKey(ids)
	isPopular, err := s.cacheProvider.TrackQueryPopularity(cacheKey)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			log.Warn("Cache miss", "error", err)
		default:
			log.Error("Cache error", "error", err)
		}
	}

	moviesFilesPath, err := s.cacheProvider.GetMoviesFilesPath(cacheKey)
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

	if moviesFilesPath == nil {
		moviesFilesPath, err := s.fileMetadataProvider.GetPathsForMovies(ids)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		err = s.cacheProvider.SetMoviesFilesPath(cacheKey, moviesFilesPath, ttl)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	return moviesFilesPath, nil
}
