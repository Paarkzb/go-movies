package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"movies-s3client.paarkz/internal/domain/models"
	"movies-s3client.paarkz/internal/repository"
)

type FileRedis struct {
	client *redis.Client
}

func NewFileRedis(client *redis.Client) FileRedis {
	return FileRedis{
		client: client,
	}
}

func (c FileRedis) SetMovieFilesPath(key string, filesPath []models.FilePath, ttl time.Duration) error {
	const op = "FileRedis.SetMovieFilesPath"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	filesPathRaw, err := json.Marshal(filesPath)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = c.client.Set(ctx, key, filesPathRaw, ttl).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c FileRedis) GetMovieFilesPath(key string) ([]models.FilePath, error) {
	const op = "FileRedis.GetMovieFilesPath"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var filesPath []models.FilePath
	filesPathRaw, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	err = json.Unmarshal(filesPathRaw, &filesPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return filesPath, nil
}

func (c FileRedis) SetMoviesFilesPath(key string, moviesFilesPath map[int64][]models.FilePath, ttl time.Duration) error {
	const op = "FileRedis.GetMoviesFilesPath"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dataRaw, err := json.Marshal(moviesFilesPath)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = c.client.Set(ctx, key, dataRaw, ttl).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c FileRedis) GetMoviesFilesPath(key string) (map[int64][]models.FilePath, error) {
	const op = "FileRedis.GetMoviesFilesPath"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dataRaw, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	var data map[int64][]models.FilePath
	err = json.Unmarshal(dataRaw, &data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return data, nil
}

func (c FileRedis) DeleteCache(key string) error {
	const op = "FileRedis.DeleteCache"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := c.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c FileRedis) CacheIncrement(key string, ttl time.Duration) (int64, error) {
	const op = "FileRedis.CacheIncrement"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	value, err := c.client.Incr(ctx, key).Result()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if ttl != 0 && value == 1 {
		c.client.Expire(ctx, key, ttl)
	}

	return value, nil
}

func (c FileRedis) TrackQueryPopularity(key string) (bool, error) {
	const op = "FileRedis.TrackQueryPopularity"

	popularityKey := fmt.Sprintf("popularity:%s", key)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var currentCount int64

	err := c.client.Get(ctx, popularityKey).Scan(&currentCount)
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			currentCount = -1
		default:
			return false, fmt.Errorf("%s: %w", op, err)
		}
	}

	var count int64
	if currentCount != -1 {
		count = currentCount + 1
	}

	c.client.Set(ctx, popularityKey, count, repository.CACHE_QUERY_COUNTER_TTL)

	return count >= repository.CACHE_POPULAR_QUERY_THRESHOLD, nil
}

func GenerateFilesCacheKey(ids []int64) string {
	return fmt.Sprintf("files:%v", ids)
}
