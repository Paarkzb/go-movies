package services

import (
	"fmt"
	"github.com/minio/minio-go/v7"
	"io"
	"log/slog"
	"movies-s3client.paarkz/internal/repository/s3storage"
	"net/url"
	"time"
)

type S3StorageProvider interface {
	Put(input s3storage.UploadInput) (string, error)
	FPut(input s3storage.UploadInput) (string, error)
	GetPresignedURL(objectName string, expiry time.Duration) (*url.URL, error)
	ListObjects(prefix string) <-chan minio.ObjectInfo
	DeleteObject(objectName string) error
}

type S3Client struct {
	log               *slog.Logger
	s3StorageProvider S3StorageProvider
}

func NewS3Client(log *slog.Logger, s3StorageProvider S3StorageProvider) *S3Client {
	return &S3Client{log: log, s3StorageProvider: s3StorageProvider}
}

func (s S3Client) Put(objectName string, file io.Reader, objectSize int64, contentType string) (string, error) {
	const op = "S3Client.Put"

	log := s.log.With("op", op)

	log.Info("Uploading", "object", objectName, "size", objectSize)

	fileURL, err := s.s3StorageProvider.Put(s3storage.UploadInput{
		FileReader:  file,
		Name:        objectName,
		Size:        objectSize,
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Uploaded")

	return fileURL, nil
}

func (s S3Client) FPut(objectName string, filePath string, contentType string) (string, error) {
	const op = "S3Client.FPut"

	log := s.log.With("op", op)

	log.Info("Uploading", "object", objectName)

	fileURL, err := s.s3StorageProvider.FPut(s3storage.UploadInput{
		FilePath:    filePath,
		Name:        objectName,
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	log.Info("Uploaded")

	return fileURL, nil
}

func (s S3Client) GetPresignedURL(objectName string, expiry time.Duration) (*url.URL, error) {
	const op = "S3Client.GetPresignedURL"

	log := s.log.With("op", op)

	log.Info("Getting", "object", objectName, "expiry", expiry)

	presignedURL, err := s.s3StorageProvider.GetPresignedURL(objectName, expiry)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	log.Info("PresignedURL", "url", presignedURL)

	return presignedURL, nil
}

func (s S3Client) ListObjects(prefix string) {
	const op = "S3Client.ListObjects"

	log := s.log.With("op", op)

	log.Info("Listing")

	objectCh := s.s3StorageProvider.ListObjects(prefix)

	for object := range objectCh {
		if object.Err != nil {
			log.Error("object error", "err", object.Err)
			return
		}
		log.Info("Listing", "object", object)
	}
}

func (s S3Client) DeleteObject(objectName string) error {
	const op = "S3Client.DeleteObject"

	log := s.log.With("op", op)

	log.Info("Deleting", "object", objectName)

	err := s.s3StorageProvider.DeleteObject(objectName)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
