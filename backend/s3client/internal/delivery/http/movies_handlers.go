package http

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"movies-s3client.paarkz/internal/domain/models"
	"movies-s3client.paarkz/internal/validator"
)

const MAX_UPLOAD_VIDEO_SIZE = 50 << 20
const MAX_UPLOAD_IMAGE_SIZE = 5 << 20

var imageTypes = map[string]bool{
	"image/png":  true,
	"image/jpeg": true,
}

var videoTypes = map[string]bool{
	"video/mp4":  true,
	"video/webm": true,
	"video/avi":  true,
}

const (
	VIDEO = iota
	IMAGE
)

func (h *Handler) uploadMovieFileHandler(w http.ResponseWriter, r *http.Request) {
	id, err := h.readIDParam(r)
	if err != nil {
		h.notFoundResponse(w, r)
		return
	}

	inputFileType := h.readString(r.URL.Query(), "type", "")
	if inputFileType == "" {
		h.badRequestResponse(w, r, errors.New("file type is required"))
		return
	}

	v := validator.New()

	fileTypesSafeList := []string{"video", "trailer", "poster", "image", "backdrop"}
	v.Check(inputFileType != "", "file type", "file type is required")
	v.Check(validator.PermittedValue(inputFileType, fileTypesSafeList...), "file type", "invalid file type value")

	if !v.Valid() {
		h.failedValidationResponse(w, r, v.Errors)
		return
	}

	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}
	if mediaType != "multipart/form-data" {
		h.badRequestResponse(w, r, errors.New("mediaType is not multipart/form-data"))
		return
	}

	var fileType int
	var uploadSize int64
	switch inputFileType {
	case "video", "trailer":
		fileType = VIDEO
		uploadSize = MAX_UPLOAD_VIDEO_SIZE
	case "poster", "image", "backdrop":
		fileType = IMAGE
		uploadSize = MAX_UPLOAD_IMAGE_SIZE
	}

	if err := r.ParseMultipartForm(uploadSize); err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}
	defer file.Close()

	uploadDir, err := getUploadDirectory(strconv.Itoa(id), inputFileType)
	if err != nil {
		h.badRequestResponse(w, r, err)
		return
	}

	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		h.serverErrorResponse(w, r, fmt.Errorf("error creating upload directory: %w", err))
		return
	}

	fileExt := filepath.Ext(fileHeader.Filename)
	fileName := fmt.Sprintf("%s_%d_%d%s", inputFileType, id, time.Now().Unix(), fileExt)
	filePath := filepath.Join(uploadDir, fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		h.serverErrorResponse(w, r, fmt.Errorf("error creating file: %w", err))
		return
	}
	defer dst.Close()

	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil && err != io.EOF {
		h.serverErrorResponse(w, r, fmt.Errorf("error reading file: %w", err))
		return
	}
	mimeType := http.DetectContentType(buffer)

	_, err = file.Seek(0, 0)
	if err != nil {
		h.serverErrorResponse(w, r, fmt.Errorf("error seeking file: %w", err))
		return
	}

	if _, err := io.Copy(dst, file); err != nil {
		h.serverErrorResponse(w, r, fmt.Errorf("error writing file: %w", err))
		return
	}

	var duration *time.Duration
	var resolution *string

	switch fileType {
	case VIDEO:
		if _, exists := videoTypes[mimeType]; !exists {
			h.badRequestResponse(w, r, fmt.Errorf("file type %s not supported", mimeType))
			return
		}

		duration, err = getVideoDuration(filePath)
		if err != nil {
			h.serverErrorResponse(w, r, err)
			return
		}

		resolution, err = getVideoResolution(filePath)
		if err != nil {
			h.serverErrorResponse(w, r, err)
			return
		}

	case IMAGE:
		if _, exists := imageTypes[mimeType]; !exists {
			h.badRequestResponse(w, r, fmt.Errorf("file type %s not supported", mimeType))
			return
		}
	default:
		h.badRequestResponse(w, r, fmt.Errorf("file type %s not supported", mimeType))
		return
	}

	fileMetadata := &models.FileMetadata{
		RfMoviesID:   id,
		Type:         inputFileType,
		OriginalName: fileHeader.Filename,
		Size:         fileHeader.Size,
		Resolution:   resolution,
		Duration:     duration,
		MimeType:     mimeType,
	}

	h.background(func() {
		url, err := h.services.S3Client.FPut(filePath, filePath, mimeType)
		if err != nil {
			errString := err.Error()
			fileMetadata.Error = &errString
			h.logError(r, err)
		}
		fileMetadata.Url = url

		err = h.services.FilesService.SaveFileMetadata(fileMetadata)
		if err != nil {
			h.logError(r, err)
		}

		// err = os.Remove(filePath)
		// if err != nil {
		// 	h.logError(r, err)
		// }
	})

	err = h.writeJSON(w, http.StatusAccepted, envelope{"message": "File will be uploaded"}, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}
