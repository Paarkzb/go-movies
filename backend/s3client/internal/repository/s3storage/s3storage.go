package s3storage

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"movies-s3client.paarkz/internal/config"
)

func NewS3Storage(cfg *config.Config) (*minio.Client, error) {
	const op = "NewS3Storage"

	minioClient, err := minio.New(cfg.S3.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3.AccessKeyID, cfg.S3.SecretAccessKey, ""),
		Region: cfg.S3.Region,
		Secure: cfg.S3.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	err = minioClient.MakeBucket(context.Background(), "movies", minio.MakeBucketOptions{})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return minioClient, nil
}
