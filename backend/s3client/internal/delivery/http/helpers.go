package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/julienschmidt/httprouter"
	"io"
	"movies-s3client.paarkz/internal/validator"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// readIDParam generic helper for getting id param from request
func (h *Handler) readIDParam(r *http.Request) (int, error) {
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil || id < 1 {
		return 0, errors.New("invalid id parameter")
	}

	return id, nil
}

// readIDParam generic helper for getting type param from request
func (h *Handler) readTypeParam(r *http.Request) (string, error) {
	params := httprouter.ParamsFromContext(r.Context())

	fileType := params.ByName("type")

	if fileType == "" {
		return "", errors.New("invalid type parameter")
	}

	return fileType, nil
}

type envelope map[string]any

// writeJSON generic helper for writing JSON to client
func (h *Handler) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {
	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	js = append(js, '\n')

	for key, value := range headers {
		w.Header()[key] = value
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(js)

	return nil
}

// readJSON generic helper for reading JSON from client
func (h *Handler) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		err = dec.Decode(&struct{}{})
		if !errors.Is(err, io.EOF) {
			return errors.New("body must only contain a singe JSON value")
		}
		return nil
	}

	var syntaxError *json.SyntaxError
	var unmarshalTypeError *json.UnmarshalTypeError
	var invalidUnmarshalError *json.InvalidUnmarshalError
	var maxBytesError *http.MaxBytesError

	switch {
	case errors.As(err, &syntaxError):
		return fmt.Errorf("body contains badly-formed JSON (at character %d)", syntaxError.Offset)
	case errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("body contains badly-formed JSON")
	case errors.As(err, &unmarshalTypeError):
		if unmarshalTypeError.Field != "" {
			return fmt.Errorf("body contains incorrect JSON type for field %q", unmarshalTypeError.Field)
		}
		return fmt.Errorf("body contains incorrect JSON type (at character %d)", unmarshalTypeError.Offset)
	case errors.Is(err, io.EOF):
		return errors.New("body must not be empty")
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		fieldName := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return fmt.Errorf("body conteins unknown key %s", fieldName)

	case errors.As(err, &maxBytesError):
		return errors.New("body must not to be lange than %d bytes")
	case errors.As(err, &invalidUnmarshalError):
		panic(err)
	default:
		return err
	}

}

// readString returns a string value from the query string, or default value if no matching key could be found.
func (h *Handler) readString(qs url.Values, key string, defaultValue string) string {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	return s
}

// readCSV reads a string value from the query string and then splits it into a slice on the comma character.
// If no matching key could be found it returns the provided default value
func (h *Handler) readCSV(qs url.Values, key string, defaultValue []string) []string {
	csv := qs.Get(key)

	if csv == "" {
		return defaultValue
	}

	return strings.Split(csv, ",")
}

// readInt reads a string value from the query string and converts it into an integer before returning.
// If no matching key could be found it returns the provided default value.
// If the value couldn't be converted to an integer, then record an error message in the provided Validator instance.
func (h *Handler) readInt(qs url.Values, key string, defaultValue int, v *validator.Validator) int {
	s := qs.Get(key)

	if s == "" {
		return defaultValue
	}

	i, err := strconv.Atoi(s)
	if err != nil {
		v.AddError(key, "must be an integer")
		return defaultValue
	}

	return i
}

func (h *Handler) background(fn func()) {
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()

		defer func() {
			if err := recover(); err != nil {
				h.log.Error(fmt.Sprintf("panic: %v", err))
			}
		}()

		fn()
	}()
}

// getUploadDirectory return path for load file based on file type
func getUploadDirectory(id string, fileType string) (string, error) {
	baseDir := filepath.Join("movies", id)

	switch fileType {
	case "video":
		return filepath.Join(baseDir, "videos"), nil
	case "poster":
		return filepath.Join(baseDir, "posters"), nil
	case "image":
		return filepath.Join(baseDir, "images"), nil
	case "backdrop":
		return filepath.Join(baseDir, "backdrops"), nil
	case "trailer":
		return filepath.Join(baseDir, "trailers"), nil
	default:
		return "", fmt.Errorf("unsupported file type: %s", fileType)
	}
}

func getVideoDuration(filePath string) (*time.Duration, error) {
	duration := 5 * time.Minute
	return &duration, nil
}

func getVideoResolution(filePath string) (*string, error) {
	resolution := "1920x1080"
	return &resolution, nil
}
