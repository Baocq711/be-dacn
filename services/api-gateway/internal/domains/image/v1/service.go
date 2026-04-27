package v1

import "context"

type Service interface {
	UploadImages(context.Context, *UploadImagesInput) (*UploadImagesResult, error)
	DeleteImages(context.Context, *DeleteImagesInput) error
}

type ServiceDeps struct {
	Client Client
}

type service struct {
	client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{
		client: deps.Client,
	}
}

func (s *service) UploadImages(ctx context.Context, input *UploadImagesInput) (*UploadImagesResult, error) {
	return s.client.UploadImages(ctx, input)
}

func (s *service) DeleteImages(ctx context.Context, input *DeleteImagesInput) error {
	return s.client.DeleteImages(ctx, input)
}
