package s3storage

import (
	"context"
	"fmt"
	"github.com/minio/minio-go/v7"
	"io"
	"net/url"
	"strings"
	"time"
)

type UploadInput struct {
	FileReader  io.Reader
	FilePath    string
	Name        string
	Size        int64
	ContentType string
}

type MovieS3Storage struct {
	mc       *minio.Client
	bucket   string
	endpoint string
}

func NewMovieS3Storage(mc *minio.Client, bucket string, endpoint string) MovieS3Storage {
	return MovieS3Storage{
		mc:       mc,
		bucket:   bucket,
		endpoint: endpoint,
	}
}

func (s MovieS3Storage) Put(input UploadInput) (string, error) {
	const op = "MovieS3Storage.Put"

	ctx := context.Background()

	_, err := s.mc.PutObject(ctx, s.bucket, input.Name, input.FileReader, input.Size, minio.PutObjectOptions{
		ContentType:  input.ContentType,
		UserMetadata: map[string]string{"x-amz-acl": "public-read"},
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return s.generateFileURL(input.Name), nil
}

func (s MovieS3Storage) FPut(input UploadInput) (string, error) {
	const op = "MovieS3Storage.Put"

	ctx := context.Background()

	_, err := s.mc.FPutObject(ctx, s.bucket, input.Name, input.FilePath, minio.PutObjectOptions{
		ContentType:  input.ContentType,
		UserMetadata: map[string]string{"x-amz-acl": "public-read"},
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return s.generateFileURL(input.Name), nil
}

func (s MovieS3Storage) GetPresignedURL(objectName string, expiry time.Duration) (*url.URL, error) {
	const op = "MovieS3Storage.Get"

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	presignedURL, err := s.mc.PresignedGetObject(ctx, s.bucket, objectName, expiry, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return presignedURL, err
}

func (s MovieS3Storage) ListObjects(prefix string) <-chan minio.ObjectInfo {
	const op = "MovieS3Storage.ListObjects"

	ctx := context.Background()

	objectCh := s.mc.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	return objectCh
}

func (s MovieS3Storage) DeleteObject(objectName string) error {
	const op = "MovieS3Storage.DeleteObject"

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	err := s.mc.RemoveObject(ctx, s.bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s MovieS3Storage) generateFileURL(fileName string) string {
	endpoint := strings.Replace(s.endpoint, "movies-localstack", "localhost", -1)
	return fmt.Sprintf("http://%s/%s/%s", endpoint, s.bucket, fileName)
}
