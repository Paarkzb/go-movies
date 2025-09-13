package repository

import (
	"errors"
	"time"
)

var (
	ErrRecordNotFound = errors.New("record not found")
	ErrEditConflict   = errors.New("edit conflict")
)

const (
	CACHE_DEFAULT_TTL             = 15 * time.Minute
	CACHE_POPULAR_QUERY_TTL       = time.Hour
	CACHE_MAX_CACHED_PAGE         = 5
	CACHE_QUERY_COUNTER_TTL       = 7 * 24 * time.Hour
	CACHE_POPULAR_QUERY_THRESHOLD = 10
)
