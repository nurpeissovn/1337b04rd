package minio

import (
	"board/internal/common"
	"board/internal/core/domain"
	"board/internal/core/ports"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinIo struct {
	mc *minio.Client
}

func NewMinio() ports.McClient {
	return &MinIo{}
}

var Ctx = context.Background()

func (m *MinIo) InitMinio() error {
	client, err := minio.New(common.AppConfig.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(common.AppConfig.MinioRootUser, common.AppConfig.MinioRootPassword, ""),
		Secure: false,
	})
	if err != nil {
		return err
	}
	m.mc = client

	exists, err := m.mc.BucketExists(Ctx, common.AppConfig.BucketName)
	if err != nil {
		return err
	}
	if !exists {
		err := m.mc.MakeBucket(Ctx, common.AppConfig.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *MinIo) CreateFile(file domain.File) (domain.File, error) {
	var ImageLink domain.File

	reader := bytes.NewReader(file.Data)

	_, err := m.mc.PutObject(Ctx, common.AppConfig.BucketName, file.FileName, reader, int64(len(file.Data)), minio.PutObjectOptions{})
	if err != nil {
		return domain.File{}, err
	}
	obj, err := m.mc.GetObject(Ctx, common.AppConfig.BucketName, file.FileName, minio.GetObjectOptions{})
	if err != nil {
		log.Println("🛑 Error fetching object:", err)
		return domain.File{}, err
	}
	defer obj.Close()

	data, err := io.ReadAll(obj)
	if err != nil {
		log.Println("🛑 Error reading object stream:", err)
		return domain.File{}, err
	}
	log.Println("✅ Downloaded bytes:", len(data))

	// err = os.WriteFile("test/"+file.FileName, data, 0644)
	// if err != nil {
	// 	log.Println("🛑 Error reading object stream:", err)
	// 	return domain.File{}, err
	// }

	objects := m.mc.ListObjects(Ctx, common.AppConfig.BucketName, minio.ListObjectsOptions{Recursive: true})
	for object := range objects {
		if object.Err != nil {
			log.Println("List error:", object.Err)
			continue
		}
		fmt.Println("▶️ Found object:", object.Key, "Size:", object.Size)
	}

	url, err := m.mc.PresignedGetObject(context.Background(),
		common.AppConfig.BucketName, // use actual bucket
		file.FileName,
		time.Hour*24, // expiry duration
		nil,
	)
	if err != nil {
		return domain.File{}, err
	}
	// ImageLink.ImageLink = "./minio-storage/" + file.FileName
	ImageLink.ImageLink = strings.Replace(url.String(), "http://minio:9000", "http://localhost:9000", 1)

	return ImageLink, nil
}
