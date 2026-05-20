package v1

import (
	"context"
	"fmt"
)

type Service interface {
	GetMe(ctx context.Context) (*GetMeResult, error)
	GetMyPermissions(ctx context.Context) (*GetMyPermissionsResult, error)
	UpdateMe(ctx context.Context, req *UpdateMeInput) (*UpdateMeResult, error)
	UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error)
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

func (s *service) GetMe(ctx context.Context) (*GetMeResult, error) {
	return s.client.GetMe(ctx)
}

func (s *service) GetMyPermissions(ctx context.Context) (*GetMyPermissionsResult, error) {
	return s.client.GetMyPermissions(ctx)
}

func (s *service) UpdateMe(ctx context.Context, req *UpdateMeInput) (*UpdateMeResult, error) {
	fmt.Printf("%+v\n", req)
	return s.client.UpdateMe(ctx, req)
}

func (s *service) UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error) {
	return s.client.UploadAvatar(ctx, req)
}
