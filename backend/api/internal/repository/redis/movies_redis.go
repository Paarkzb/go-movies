package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"movies-api.paarkz/internal/domain/models"
	"movies-api.paarkz/internal/filters"
	"movies-api.paarkz/internal/repository"
)

type MovieRedis struct {
	client *redis.Client
}

func NewMovieRedis(client *redis.Client) MovieRedis {
	return MovieRedis{client: client}
}

func (c MovieRedis) SetMovie(key string, movie *models.Movie, ttl time.Duration) error {
	const op = "MovieRedis.SetMovie"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	movieRaw, err := json.Marshal(movie)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = c.client.Set(ctx, key, movieRaw, ttl).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c MovieRedis) GetMovie(key string) (*models.Movie, error) {
	const op = "MovieRedis.GetMovie"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var movie models.Movie

	movieRaw, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	err = json.Unmarshal(movieRaw, &movie)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &movie, nil
}

func (c MovieRedis) SetMovies(key string, movies []*models.Movie, metadata filters.Metadata, ttl time.Duration) error {
	const op = "MovieRedis.SetMovies"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	data := struct {
		Movies   []*models.Movie  `json:"movies"`
		Metadata filters.Metadata `json:"metadata"`
	}{
		Movies:   movies,
		Metadata: metadata,
	}
	dataRaw, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	err = c.client.Set(ctx, key, dataRaw, ttl).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c MovieRedis) GetMovies(key string) ([]*models.Movie, filters.Metadata, error) {
	const op = "MovieRedis.GetMovies"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dataRaw, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
	}

	data := struct {
		Movies   []*models.Movie  `json:"movies"`
		Metadata filters.Metadata `json:"metadata"`
	}{}
	err = json.Unmarshal(dataRaw, &data)
	if err != nil {
		return nil, filters.Metadata{}, fmt.Errorf("%s: %w", op, err)
	}

	return data.Movies, data.Metadata, nil
}

func (c MovieRedis) DeleteCache(key string) error {
	const op = "MovieRedis.DeleteCache"

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := c.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (c MovieRedis) CacheIncrement(key string, ttl time.Duration) (int64, error) {
	const op = "MovieRedis.CacheIncrement"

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

func (c MovieRedis) TrackQueryPopularity(key string) (bool, error) {
	const op = "MovieRedis.TrackQueryPopularity"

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

func GenerateMoviesCacheKey(title string, genres []string, dataFilters filters.Filters) string {
	return fmt.Sprintf("movies:%s:%s:%v", title, genres, dataFilters)
}
