package models

import "time"

type FileMetadata struct {
	ID           int            `json:"id"`
	RfMoviesID   int            `json:"rf_movie_id"`
	Type         string         `json:"type"`
	Url          string         `json:"url"`
	OriginalName string         `json:"original_name"`
	Size         int64          `json:"size"`
	MimeType     string         `json:"mime_type"`
	Duration     *time.Duration `json:"duration,omitzero"`
	Resolution   *string        `json:"resolution,omitzero"`
	Error        *string        `json:"error,omitzero"`
	CreatedAt    string         `json:"-"`
}

type FilePath struct {
	Type string `json:"type"`
	Url  string `json:"url"`
}

type FileUrl struct {
	Posters   []string `json:"posters,omitzero"`
	Backdrops []string `json:"backdrops,omitzero"`
	Images    []string `json:"images,omitzero"`
	Videos    []string `json:"videos,omitzero"`
	Trailers  []string `json:"trailers,omitzero"`
}

func NewFileUrl() FileUrl {
	return FileUrl{
		Posters:   make([]string, 0, 1),
		Images:    make([]string, 0, 1),
		Videos:    make([]string, 0, 1),
		Trailers:  make([]string, 0, 1),
		Backdrops: make([]string, 0, 10),
	}
}
