package v1

import "context"

type Service interface {
	ListPermissions(context.Context, *ListPermissionsInput) (*ListPermissionsResult, error)
	CreatePermission(context.Context, *CreatePermissionInput) (*CreatePermissionResult, error)
	GetPermissionById(context.Context, *GetPermissionByIdInput) (*GetPermissionByIdResult, error)
	UpdatePermission(context.Context, *UpdatePermissionInput) (*UpdatePermissionResult, error)
	SoftDeletePermission(context.Context, *SoftDeletePermissionInput) error
	RestorePermission(context.Context, *RestorePermissionInput) (*RestorePermissionResult, error)
}

type service struct {
	client Client
}

type ServiceDeps struct {
	Client Client
}

func NewService(deps ServiceDeps) Service {
	return &service{client: deps.Client}
}

func (s *service) ListPermissions(ctx context.Context, input *ListPermissionsInput) (*ListPermissionsResult, error) {
	return s.client.ListPermissions(ctx, input)
}

func (s *service) CreatePermission(ctx context.Context, input *CreatePermissionInput) (*CreatePermissionResult, error) {
	return s.client.CreatePermission(ctx, input)
}

func (s *service) GetPermissionById(ctx context.Context, input *GetPermissionByIdInput) (*GetPermissionByIdResult, error) {
	return s.client.GetPermissionById(ctx, input)
}

func (s *service) UpdatePermission(ctx context.Context, input *UpdatePermissionInput) (*UpdatePermissionResult, error) {
	return s.client.UpdatePermission(ctx, input)
}

func (s *service) SoftDeletePermission(ctx context.Context, input *SoftDeletePermissionInput) error {
	return s.client.SoftDeletePermission(ctx, input)
}

func (s *service) RestorePermission(ctx context.Context, input *RestorePermissionInput) (*RestorePermissionResult, error) {
	return s.client.RestorePermission(ctx, input)
}
