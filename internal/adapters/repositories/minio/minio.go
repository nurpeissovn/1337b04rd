package minio

import (
	"board/internal/core/domain"
	"bytes"
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIo struct {
	mc     *minio.Client
	public string
}

var Ctx = context.Background()

func NewMinio(URL, Key, Secret, PublicURL string) (*MinIo, error) {
	client, err := minio.New(URL, &minio.Options{
		Creds:  credentials.NewStaticV4(Key, Secret, ""),
		Secure: false,
	})
	if err != nil {
		return nil, err
	}

	return &MinIo{mc: client, public: PublicURL}, nil
}

func (m *MinIo) CreateBucket(Bucket string) error {

	exists, err := m.mc.BucketExists(Ctx, Bucket)
	if err != nil {
		return err
	}
	if !exists {
		err := m.mc.MakeBucket(Ctx, Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *MinIo) CreateFile(Bucket string, file domain.File) (domain.File, error) {
	var ImageLink domain.File

	reader := bytes.NewReader(file.Data)

	_, err := m.mc.PutObject(Ctx, Bucket, file.FileName, reader, int64(len(file.Data)), minio.PutObjectOptions{})
	if err != nil {
		return domain.File{}, err
	}

	ImageLink.ImageLink = fmt.Sprintf("%s/%s/%s", m.public, Bucket, file.FileName)

	return ImageLink, nil
}
