package v1

import "context"

type Service interface {
	ListRoles(context.Context, *ListRolesInput) (*ListRolesResult, error)
	CreateRole(context.Context, *CreateRoleInput) (*CreateRoleResult, error)
	GetRoleById(context.Context, *GetRoleByIdInput) (*GetRoleByIdResult, error)
	UpdateRole(context.Context, *UpdateRoleInput) (*UpdateRoleResult, error)
	SoftDeleteRole(context.Context, *SoftDeleteRoleInput) error
	RestoreRole(context.Context, *RestoreRoleInput) (*RestoreRoleResult, error)
	ReplaceRolePermissions(context.Context, *ReplaceRolePermissionsInput) (*ReplaceRolePermissionsResult, error)
	ListUsersByRole(context.Context, *ListUsersByRoleInput) (*ListUsersByRoleResult, error)
	AssignUserRole(context.Context, *AssignUserRoleInput) (*AssignUserRoleResult, error)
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

func (s *service) ListRoles(ctx context.Context, input *ListRolesInput) (*ListRolesResult, error) {
	return s.client.ListRoles(ctx, input)
}

func (s *service) CreateRole(ctx context.Context, input *CreateRoleInput) (*CreateRoleResult, error) {
	return s.client.CreateRole(ctx, input)
}

func (s *service) GetRoleById(ctx context.Context, input *GetRoleByIdInput) (*GetRoleByIdResult, error) {
	return s.client.GetRoleById(ctx, input)
}

func (s *service) UpdateRole(ctx context.Context, input *UpdateRoleInput) (*UpdateRoleResult, error) {
	return s.client.UpdateRole(ctx, input)
}

func (s *service) SoftDeleteRole(ctx context.Context, input *SoftDeleteRoleInput) error {
	return s.client.SoftDeleteRole(ctx, input)
}

func (s *service) RestoreRole(ctx context.Context, input *RestoreRoleInput) (*RestoreRoleResult, error) {
	return s.client.RestoreRole(ctx, input)
}

func (s *service) ReplaceRolePermissions(ctx context.Context, input *ReplaceRolePermissionsInput) (*ReplaceRolePermissionsResult, error) {
	return s.client.ReplaceRolePermissions(ctx, input)
}

func (s *service) ListUsersByRole(ctx context.Context, input *ListUsersByRoleInput) (*ListUsersByRoleResult, error) {
	return s.client.ListUsersByRole(ctx, input)
}

func (s *service) AssignUserRole(ctx context.Context, input *AssignUserRoleInput) (*AssignUserRoleResult, error) {
	return s.client.AssignUserRole(ctx, input)
}
