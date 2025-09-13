package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"movies-api.paarkz/internal/domain/models"
	"movies-api.paarkz/internal/filters"
	"movies-api.paarkz/internal/repository"
	"movies-api.paarkz/internal/validator"
	s3client_pb "movies-api.paarkz/protos/gen/s3client/protos"
)

func (h *Handler) createMovieHandler(w http.ResponseWriter, r *http.Request) {

	var input struct {
		Title   string         `json:"title"`
		Year    int            `json:"year"`
		Runtime models.Runtime `json:"runtime"`
		Genres  []string       `json:"genres"`
	}

	err := h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	movie := &models.Movie{
		Title:   input.Title,
		Year:    input.Year,
		Runtime: input.Runtime,
		Genres:  input.Genres,
	}

	v := validator.New()

	if models.ValidateMovie(v, movie); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = h.services.MoviesService.Insert(movie)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/movies/%d", movie.ID))

	err = h.writeJSON(w, http.StatusCreated, envelope{"movie": movie}, headers)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) showMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := h.readIDParam(r)
	if err != nil {
		h.notFoundResponse(w, r)
		return
	}

	movie, err := h.services.MoviesService.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			h.notFoundResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := h.GRPCS3Client.GetMovieFiles(ctx, &s3client_pb.GetMovieFilesRequest{Id: int64(movie.ID)})
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"movie": movie, "files": resp.Files}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) updateMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := h.readIDParam(r)
	if err != nil {
		h.notFoundResponse(w, r)
		return
	}

	movie, err := h.services.MoviesService.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			h.notFoundResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	if r.Header.Get("X-Expected-Version") != "" {
		if strconv.Itoa(movie.Version) != r.Header.Get("X-Expected-Version") {
			h.editConflictResponse(w, r)
			return
		}
	}

	var input struct {
		Title   *string         `json:"title"`
		Year    *int            `json:"year"`
		Runtime *models.Runtime `json:"runtime"`
		Genres  []string        `json:"genres"`
	}

	err = h.readJSON(w, r, &input)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	if input.Title != nil {
		movie.Title = *input.Title
	}
	if input.Year != nil {
		movie.Year = *input.Year
	}
	if input.Runtime != nil {
		movie.Runtime = *input.Runtime
	}
	if input.Genres != nil {
		movie.Genres = input.Genres
	}

	v := validator.New()

	if models.ValidateMovie(v, movie); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = h.services.MoviesService.Update(movie)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEditConflict):
			h.editConflictResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) deleteMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := h.readIDParam(r)
	if err != nil {
		h.notFoundResponse(w, r)
		return
	}

	err = h.services.MoviesService.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrRecordNotFound):
			h.notFoundResponse(w, r)
		default:
			h.serverErrorResponse(w, r, err)
		}
		return
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"message": "movie successfully deleted"}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}

func (h *Handler) listMoviesHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title  string
		Genres []string
		filters.Filters
	}

	v := validator.New()

	qs := r.URL.Query()

	input.Title = h.readString(qs, "title", "")
	input.Genres = h.readCSV(qs, "genres", []string{})

	input.Filters.Page = h.readInt(qs, "page", 1, v)
	input.Filters.PageSize = h.readInt(qs, "page_size", 20, v)

	input.Filters.Sort = h.readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "title", "year", "runtime", "-id", "-title", "-year", "-runtime"}

	if filters.ValidateFilters(v, input.Filters); !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	movies, metadata, err := h.services.MoviesService.GetAll(input.Title, input.Genres, input.Filters)
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	ids := make([]int64, 0, len(movies))
	for _, movie := range movies {
		ids = append(ids, int64(movie.ID))
	}

	resp, err := h.GRPCS3Client.GetMultipleMovieFiles(ctx, &s3client_pb.GetMultipleMovieFilesRequest{Id: ids})
	if err != nil {
		h.serverErrorResponse(w, r, err)
		return
	}

	err = h.writeJSON(w, http.StatusOK, envelope{"metadata": metadata, "movies": movies, "files": resp}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}
