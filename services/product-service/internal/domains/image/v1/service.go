package v1

import (
	"context"
	"fmt"
	"strings"

	"github.com/Baocq711/be-dacn/product-service/internal/domains/image/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	Cloudinary *cloudinary.Client
	Grpc       *grpc.Error
}

type Service interface {
	UploadImages(context.Context, *dto.UploadImagesInput, metadata.RequestMetadata) (*dto.UploadImagesResponse, error)
	DeleteImages(context.Context, *dto.DeleteImagesInput, metadata.RequestMetadata) error
}

type service struct {
	cloudinary *cloudinary.Client
	grpc       *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		cloudinary: deps.Cloudinary,
		grpc:       deps.Grpc,
	}
}

func (s *service) UploadImages(ctx context.Context, input *dto.UploadImagesInput, md metadata.RequestMetadata) (*dto.UploadImagesResponse, error) {
	images := make([]*dto.Image, 0, len(input.Files))

	for _, file := range input.Files {
		fileName := strings.TrimSpace(file.FileName)
		fileName = strings.ReplaceAll(fileName, " ", "_")
		if dotIdx := strings.LastIndex(fileName, "."); dotIdx != -1 {
			fileName = fileName[:dotIdx]
		}

		uniqueName := fmt.Sprintf("%s_%s", uuid.New().String(), fileName)

		url, objectKey, err := s.cloudinary.UploadWithObjectKey(ctx, file.Data, input.Folder, uniqueName)
		if err != nil {
			return nil, s.grpc.WithLoggerMessage("Lỗi khi tải ảnh lên").WithErr(err).Internal()
		}

		images = append(images, &dto.Image{
			Url:       url,
			ObjectKey: objectKey,
		})
	}

	return &dto.UploadImagesResponse{
		Images: images,
	}, nil
}

func (s *service) DeleteImages(ctx context.Context, input *dto.DeleteImagesInput, md metadata.RequestMetadata) error {
	for _, objectKey := range input.ObjectKeys {
		if err := s.cloudinary.DeleteByObjectKey(ctx, objectKey); err != nil {
			return s.grpc.WithLoggerMessage("Lỗi khi xoá ảnh").WithErr(err).Internal()
		}
	}

	return nil
}
