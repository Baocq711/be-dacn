package v1

import (
	"context"
)

type Service interface {
	GetMe(ctx context.Context) (*GetMeResult, error)
	GetMyPermissions(ctx context.Context) (*GetMyPermissionsResult, error)
	UpdateMe(ctx context.Context, req *UpdateMeInput) (*UpdateMeResult, error)
	UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error)
	ListUsers(ctx context.Context, req *ListUsersInput) (*ListUsersResult, error)
	AdminGetUserById(ctx context.Context, req *AdminGetUserByIdInput) (*AdminGetUserByIdResult, error)
	AdminUpdateUserById(ctx context.Context, req *AdminUpdateUserByIdInput) (*AdminUpdateUserByIdResult, error)
	DeleteUserById(ctx context.Context, req *DeleteUserByIdInput) error
	AdminCreateUser(ctx context.Context, req *AdminCreateUserInput) (*AdminCreateUserResult, error)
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
	return s.client.UpdateMe(ctx, req)
}

func (s *service) UploadAvatar(ctx context.Context, req *UploadAvatarInput) (*UploadAvatarResult, error) {
	return s.client.UploadAvatar(ctx, req)
}

func (s *service) ListUsers(ctx context.Context, req *ListUsersInput) (*ListUsersResult, error) {
	return s.client.ListUsers(ctx, req)
}

func (s *service) AdminGetUserById(ctx context.Context, req *AdminGetUserByIdInput) (*AdminGetUserByIdResult, error) {
	return s.client.AdminGetUserById(ctx, req)
}

func (s *service) AdminUpdateUserById(ctx context.Context, req *AdminUpdateUserByIdInput) (*AdminUpdateUserByIdResult, error) {
	return s.client.AdminUpdateUserById(ctx, req)
}

func (s *service) DeleteUserById(ctx context.Context, req *DeleteUserByIdInput) error {
	return s.client.DeleteUserById(ctx, req)
}

func (s *service) AdminCreateUser(ctx context.Context, req *AdminCreateUserInput) (*AdminCreateUserResult, error) {
	return s.client.AdminCreateUser(ctx, req)
}
