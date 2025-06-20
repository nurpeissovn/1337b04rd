package common

import (
	"board/internal/core/domain"
	"errors"
	"os"
)

var AppConfig *domain.Minio

func LoadConfig() error {

	AppConfig = &domain.Minio{

		MinioEndpoint:     os.Getenv("MINIO_ENDPOINT"),
		MinioRootUser:     os.Getenv("MINIO_ROOT_USER"),
		MinioRootPassword: os.Getenv("MINIO_ROOT_PASS"),
		BucketName:        os.Getenv("MINIO_BUCKETNAME"),
	}

	if AppConfig.MinioEndpoint == "" || AppConfig.MinioRootUser == "" || AppConfig.MinioRootPassword == "" {
		return errors.New("MinIO config missing required environment variables")
	}
	return nil
}
