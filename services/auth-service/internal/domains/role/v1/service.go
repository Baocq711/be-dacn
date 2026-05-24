package v1

import (
	"context"
	"errors"
	"strings"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/role/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	platformDb "github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	dbErr "github.com/Baocq711/be-dacn/shared/pkg/errors/db"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/google/uuid"
)

const superAdminRoleCode = "SUPER_ADMIN"

type ServiceDeps struct {
	Repository Repository
	Tx         platformDb.TxManager
	Grpc       *grpcError.Error
	Cache      *cache.RolePermissionCache
	Logger     *logger.Logger
}

type Service interface {
	ListRoles(context.Context, *dto.ListRolesInput, metadata.RequestMetadata) (*dto.ListRolesResponse, error)
	CreateRole(context.Context, *dto.CreateRoleInput, metadata.RequestMetadata) (*dto.CreateRoleResponse, error)
	GetRoleById(context.Context, *dto.GetRoleByIdInput, metadata.RequestMetadata) (*dto.GetRoleByIdResponse, error)
	UpdateRole(context.Context, *dto.UpdateRoleInput, metadata.RequestMetadata) (*dto.UpdateRoleResponse, error)
	SoftDeleteRole(context.Context, *dto.SoftDeleteRoleInput, metadata.RequestMetadata) error
	RestoreRole(context.Context, *dto.RestoreRoleInput, metadata.RequestMetadata) (*dto.RestoreRoleResponse, error)
	ReplaceRolePermissions(context.Context, *dto.ReplaceRolePermissionsInput, metadata.RequestMetadata) (*dto.ReplaceRolePermissionsResponse, error)
	ListUsersByRole(context.Context, *dto.ListUsersByRoleInput, metadata.RequestMetadata) (*dto.ListUsersByRoleResponse, error)
	AssignUserRole(context.Context, *dto.AssignUserRoleInput, metadata.RequestMetadata) (*dto.AssignUserRoleResponse, error)
	GetUserRole(context.Context, *dto.GetUserRoleInput, metadata.RequestMetadata) (*dto.GetUserRoleResponse, error)
	GetRolePermissions(context.Context, *dto.GetRolePermissionsInput, metadata.RequestMetadata) (*dto.GetRolePermissionsResponse, error)
	CheckRolePermissions(context.Context, *dto.CheckRolePermissionsInput, metadata.RequestMetadata) (*dto.CheckRolePermissionsResponse, error)
}

type service struct {
	repository Repository
	tx         platformDb.TxManager
	grpc       *grpcError.Error
	cache      *cache.RolePermissionCache
	logger     *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	var log *logger.Logger
	if deps.Logger != nil {
		log = deps.Logger.WithComponent("RoleService")
	}
	return &service{
		repository: deps.Repository,
		tx:         deps.Tx,
		grpc:       deps.Grpc,
		cache:      deps.Cache,
		logger:     log,
	}
}

func (s *service) ListRoles(ctx context.Context, input *dto.ListRolesInput, md metadata.RequestMetadata) (*dto.ListRolesResponse, error) {
	if input == nil {
		input = &dto.ListRolesInput{}
	}

	page := int64(1)
	limit := int64(10)
	var search *string
	orderDir := "desc"
	if input.PaginationRequest != nil {
		if input.PaginationRequest.Page != nil && *input.PaginationRequest.Page > 0 {
			page = *input.PaginationRequest.Page
		}
		if input.PaginationRequest.Limit != nil && *input.PaginationRequest.Limit > 0 {
			limit = *input.PaginationRequest.Limit
		}
		search = input.PaginationRequest.Search
		if input.PaginationRequest.Order != nil && strings.ToLower(input.PaginationRequest.Order.String()) == "asc" {
			orderDir = "asc"
		}
	}
	offset := (page - 1) * limit
	includePermissionCount := input.IncludePermissionCount != nil && *input.IncludePermissionCount

	roles, err := s.repository.ListRoles(ctx, &dto.ListRolesParams{
		Code:                   input.Code,
		IsActive:               input.IsActive,
		Search:                 search,
		IncludePermissionCount: includePermissionCount,
		OrderBy:                "created_at",
		OrderDir:               orderDir,
		LimitValue:             limit,
		OffsetValue:            offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách role")
	}

	total, err := s.repository.CountRoles(ctx, &dto.CountRolesParams{
		Code:     input.Code,
		IsActive: input.IsActive,
		Search:   search,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách role")
	}

	roleResponses := make([]*dto.Role, 0, len(roles))
	for _, r := range roles {
		if r == nil {
			continue
		}
		var createdBy, updatedBy, deletedBy *string
		if r.CreatedBy != nil {
			str := r.CreatedBy.String()
			createdBy = &str
		}
		if r.UpdatedBy != nil {
			str := r.UpdatedBy.String()
			updatedBy = &str
		}
		if r.DeletedBy != nil {
			str := r.DeletedBy.String()
			deletedBy = &str
		}
		roleResponses = append(roleResponses, &dto.Role{
			RoleId:          r.RoleId,
			Code:            r.Code,
			Name:            r.Name,
			Description:     r.Description,
			IsSystem:        r.IsSystem,
			IsActive:        r.IsActive,
			CreatedAt:       &r.CreatedAt,
			UpdatedAt:       &r.UpdatedAt,
			DeletedAt:       r.DeletedAt,
			CreatedBy:       createdBy,
			UpdatedBy:       updatedBy,
			DeletedBy:       deletedBy,
			PermissionCount: r.PermissionCount,
		})
	}

	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.ListRolesResponse{
		Roles: roleResponses,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) CreateRole(ctx context.Context, input *dto.CreateRoleInput, md metadata.RequestMetadata) (*dto.CreateRoleResponse, error) {
	roleDetail := &dto.RoleDetail{}
	err := s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
		roleRepository := NewRepository(q)

		createdBy := md.UserId
		createRoleResult, err := roleRepository.CreateRole(ctx, &dto.CreateRoleParams{
			Code:        input.Code,
			Name:        input.Name,
			Description: input.Description,
			IsSystem:    false,
			IsActive:    input.IsActive,
			CreatedBy:   &createdBy,
			UpdatedBy:   &createdBy,
		})
		if err != nil {
			return err
		}

		var createdByStr, updatedByStr, deletedByStr *string
		if createRoleResult.CreatedBy != nil {
			str := createRoleResult.CreatedBy.String()
			createdByStr = &str
		}
		if createRoleResult.UpdatedBy != nil {
			str := createRoleResult.UpdatedBy.String()
			updatedByStr = &str
		}
		if createRoleResult.DeletedBy != nil {
			str := createRoleResult.DeletedBy.String()
			deletedByStr = &str
		}
		roleDetail.Role = &dto.Role{
			RoleId:      createRoleResult.RoleId,
			Code:        createRoleResult.Code,
			Name:        createRoleResult.Name,
			Description: createRoleResult.Description,
			IsSystem:    createRoleResult.IsSystem,
			IsActive:    createRoleResult.IsActive,
			CreatedAt:   &createRoleResult.CreatedAt,
			UpdatedAt:   &createRoleResult.UpdatedAt,
			DeletedAt:   createRoleResult.DeletedAt,
			CreatedBy:   createdByStr,
			UpdatedBy:   updatedByStr,
			DeletedBy:   deletedByStr,
		}

		if len(input.PermissionIds) > 0 {
			addParams := make([]*dto.AddRolePermissionsParams, 0, len(input.PermissionIds))
			for _, pid := range input.PermissionIds {
				addParams = append(addParams, &dto.AddRolePermissionsParams{
					RoleId:       createRoleResult.RoleId,
					PermissionId: pid,
				})
			}
			if _, err := roleRepository.AddRolePermissions(ctx, addParams); err != nil {
				return err
			}
		}

		permissions, err := roleRepository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: createRoleResult.RoleId,
		})
		if err != nil {
			return err
		}
		perms := make([]*dto.RolePermission, 0, len(permissions))
		for _, p := range permissions {
			if p == nil {
				continue
			}
			code := ""
			if p.Code != nil {
				code = *p.Code
			}
			perms = append(perms, &dto.RolePermission{
				PermissionId: p.PermissionId,
				Code:         code,
				Resource:     p.Resource,
				Action:       p.Action,
				Name:         p.Name,
				Description:  p.Description,
				IsSystem:     p.IsSystem,
				IsActive:     p.IsActive,
				CreatedAt:    &p.CreatedAt,
				UpdatedAt:    &p.UpdatedAt,
				DeletedAt:    p.DeletedAt,
			})
		}
		roleDetail.Permissions = perms

		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRoleCodeAlreadyExists):
			return nil, s.grpc.AlreadyExists("Mã role đã tồn tại")
		case errors.Is(err, dbErr.ErrForeignKeyViolation):
			return nil, s.grpc.NotFound("Một hoặc nhiều quyền không tồn tại")
		default:
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo role")
		}
	}

	return &dto.CreateRoleResponse{RoleDetail: roleDetail}, nil
}

func (s *service) GetRoleById(ctx context.Context, input *dto.GetRoleByIdInput, md metadata.RequestMetadata) (*dto.GetRoleByIdResponse, error) {
	roleResult, err := s.repository.GetRoleById(ctx, &dto.GetRoleByIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return nil, s.grpc.NotFound("Role không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy role")
	}

	var createdBy, updatedBy, deletedBy *string
	if roleResult.CreatedBy != nil {
		str := roleResult.CreatedBy.String()
		createdBy = &str
	}
	if roleResult.UpdatedBy != nil {
		str := roleResult.UpdatedBy.String()
		updatedBy = &str
	}
	if roleResult.DeletedBy != nil {
		str := roleResult.DeletedBy.String()
		deletedBy = &str
	}
	roleDetail := &dto.RoleDetail{Role: &dto.Role{
		RoleId:      roleResult.RoleId,
		Code:        roleResult.Code,
		Name:        roleResult.Name,
		Description: roleResult.Description,
		IsSystem:    roleResult.IsSystem,
		IsActive:    roleResult.IsActive,
		CreatedAt:   &roleResult.CreatedAt,
		UpdatedAt:   &roleResult.UpdatedAt,
		DeletedAt:   roleResult.DeletedAt,
		CreatedBy:   createdBy,
		UpdatedBy:   updatedBy,
		DeletedBy:   deletedBy,
	}}

	if input.IncludePermissions != nil && *input.IncludePermissions {
		permissions, err := s.repository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền của role")
		}
		perms := make([]*dto.RolePermission, 0, len(permissions))
		for _, p := range permissions {
			if p == nil {
				continue
			}
			code := ""
			if p.Code != nil {
				code = *p.Code
			}
			perms = append(perms, &dto.RolePermission{
				PermissionId: p.PermissionId,
				Code:         code,
				Resource:     p.Resource,
				Action:       p.Action,
				Name:         p.Name,
				Description:  p.Description,
				IsSystem:     p.IsSystem,
				IsActive:     p.IsActive,
				CreatedAt:    &p.CreatedAt,
				UpdatedAt:    &p.UpdatedAt,
				DeletedAt:    p.DeletedAt,
			})
		}
		roleDetail.Permissions = perms
	}

	return &dto.GetRoleByIdResponse{RoleDetail: roleDetail}, nil
}

func (s *service) UpdateRole(ctx context.Context, input *dto.UpdateRoleInput, md metadata.RequestMetadata) (*dto.UpdateRoleResponse, error) {
	updatedBy := md.UserId
	res, err := s.repository.UpdateRole(ctx, &dto.UpdateRoleParams{
		RoleId:      input.RoleId,
		Name:        input.Name,
		Description: input.Description,
		IsActive:    input.IsActive,
		UpdatedBy:   &updatedBy,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return nil, s.grpc.NotFound("Role không tồn tại hoặc là role hệ thống không thể cập nhật")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật role")
	}

	s.invalidateRoleCache(ctx, input.RoleId)

	var createdByStr, updatedByStr, deletedByStr *string
	if res.CreatedBy != nil {
		str := res.CreatedBy.String()
		createdByStr = &str
	}
	if res.UpdatedBy != nil {
		str := res.UpdatedBy.String()
		updatedByStr = &str
	}
	if res.DeletedBy != nil {
		str := res.DeletedBy.String()
		deletedByStr = &str
	}
	return &dto.UpdateRoleResponse{Role: &dto.Role{
		RoleId:      res.RoleId,
		Code:        res.Code,
		Name:        res.Name,
		Description: res.Description,
		IsSystem:    res.IsSystem,
		IsActive:    res.IsActive,
		CreatedAt:   &res.CreatedAt,
		UpdatedAt:   &res.UpdatedAt,
		DeletedAt:   res.DeletedAt,
		CreatedBy:   createdByStr,
		UpdatedBy:   updatedByStr,
		DeletedBy:   deletedByStr,
	}}, nil
}

func (s *service) SoftDeleteRole(ctx context.Context, input *dto.SoftDeleteRoleInput, md metadata.RequestMetadata) error {
	role, err := s.repository.GetRoleById(ctx, &dto.GetRoleByIdParams{RoleId: input.RoleId})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return s.grpc.NotFound("Role không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra role")
	}
	if role.IsSystem {
		return s.grpc.PermissionDenied("Role hệ thống không thể xóa")
	}

	if role.Code == superAdminRoleCode {
		count, err := s.repository.CountActiveSuperAdmins(ctx)
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra SUPER_ADMIN cuối cùng")
		}
		if count <= 1 {
			return s.grpc.FailedPrecondition("Không thể xóa SUPER_ADMIN cuối cùng")
		}
	}

	count, err := s.repository.CountUsersByRoleId(ctx, &dto.CountUsersByRoleIdParams{RoleId: input.RoleId})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra người dùng đang dùng role")
	}
	if count > 0 {
		return s.grpc.FailedPrecondition("Role đang được sử dụng, không thể xóa")
	}

	deletedBy := md.UserId
	_, err = s.repository.SoftDeleteRole(ctx, &dto.SoftDeleteRoleParams{
		RoleId:    input.RoleId,
		DeletedBy: &deletedBy,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return s.grpc.NotFound("Role không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xóa role")
	}

	s.invalidateRoleCache(ctx, input.RoleId)
	return nil
}

func (s *service) RestoreRole(ctx context.Context, input *dto.RestoreRoleInput, md metadata.RequestMetadata) (*dto.RestoreRoleResponse, error) {
	updatedBy := md.UserId
	res, err := s.repository.RestoreRole(ctx, &dto.RestoreRoleParams{
		RoleId:    input.RoleId,
		UpdatedBy: &updatedBy,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return nil, s.grpc.NotFound("Role không tồn tại hoặc chưa bị xóa")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi khôi phục role")
	}

	s.invalidateRoleCache(ctx, input.RoleId)

	var createdByStr, updatedByStr, deletedByStr *string
	if res.CreatedBy != nil {
		str := res.CreatedBy.String()
		createdByStr = &str
	}
	if res.UpdatedBy != nil {
		str := res.UpdatedBy.String()
		updatedByStr = &str
	}
	if res.DeletedBy != nil {
		str := res.DeletedBy.String()
		deletedByStr = &str
	}
	return &dto.RestoreRoleResponse{Role: &dto.Role{
		RoleId:      res.RoleId,
		Code:        res.Code,
		Name:        res.Name,
		Description: res.Description,
		IsSystem:    res.IsSystem,
		IsActive:    res.IsActive,
		CreatedAt:   &res.CreatedAt,
		UpdatedAt:   &res.UpdatedAt,
		DeletedAt:   res.DeletedAt,
		CreatedBy:   createdByStr,
		UpdatedBy:   updatedByStr,
		DeletedBy:   deletedByStr,
	}}, nil
}

func (s *service) ReplaceRolePermissions(ctx context.Context, input *dto.ReplaceRolePermissionsInput, md metadata.RequestMetadata) (*dto.ReplaceRolePermissionsResponse, error) {
	roleDetail := &dto.RoleDetail{}
	err := s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
		roleRepository := NewRepository(q)

		roleResult, err := roleRepository.GetRoleById(ctx, &dto.GetRoleByIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return err
		}
		if roleResult.IsSystem {
			return ErrSystemRoleProtected
		}

		var createdByStr, updatedByStr, deletedByStr *string
		if roleResult.CreatedBy != nil {
			str := roleResult.CreatedBy.String()
			createdByStr = &str
		}
		if roleResult.UpdatedBy != nil {
			str := roleResult.UpdatedBy.String()
			updatedByStr = &str
		}
		if roleResult.DeletedBy != nil {
			str := roleResult.DeletedBy.String()
			deletedByStr = &str
		}
		roleDetail.Role = &dto.Role{
			RoleId:      roleResult.RoleId,
			Code:        roleResult.Code,
			Name:        roleResult.Name,
			Description: roleResult.Description,
			IsSystem:    roleResult.IsSystem,
			IsActive:    roleResult.IsActive,
			CreatedAt:   &roleResult.CreatedAt,
			UpdatedAt:   &roleResult.UpdatedAt,
			DeletedAt:   roleResult.DeletedAt,
			CreatedBy:   createdByStr,
			UpdatedBy:   updatedByStr,
			DeletedBy:   deletedByStr,
		}

		_, err = roleRepository.DeleteRolePermissionsByRoleId(ctx, &dto.DeleteRolePermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return err
		}

		if len(input.PermissionIds) > 0 {
			addParams := make([]*dto.AddRolePermissionsParams, 0, len(input.PermissionIds))
			for _, pid := range input.PermissionIds {
				addParams = append(addParams, &dto.AddRolePermissionsParams{
					RoleId:       input.RoleId,
					PermissionId: pid,
				})
			}
			if _, err := roleRepository.AddRolePermissions(ctx, addParams); err != nil {
				return err
			}
		}

		permissions, err := roleRepository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return err
		}
		perms := make([]*dto.RolePermission, 0, len(permissions))
		for _, p := range permissions {
			if p == nil {
				continue
			}
			code := ""
			if p.Code != nil {
				code = *p.Code
			}
			perms = append(perms, &dto.RolePermission{
				PermissionId: p.PermissionId,
				Code:         code,
				Resource:     p.Resource,
				Action:       p.Action,
				Name:         p.Name,
				Description:  p.Description,
				IsSystem:     p.IsSystem,
				IsActive:     p.IsActive,
				CreatedAt:    &p.CreatedAt,
				UpdatedAt:    &p.UpdatedAt,
				DeletedAt:    p.DeletedAt,
			})
		}
		roleDetail.Permissions = perms

		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrRoleNotFound):
			return nil, s.grpc.NotFound("Role không tồn tại")
		case errors.Is(err, ErrSystemRoleProtected):
			return nil, s.grpc.PermissionDenied("Role hệ thống không thể thay đổi quyền")
		case errors.Is(err, dbErr.ErrForeignKeyViolation):
			return nil, s.grpc.NotFound("Một hoặc nhiều quyền không tồn tại")
		default:
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi thay thế quyền của role")
		}
	}

	s.invalidateRoleCache(ctx, input.RoleId)
	return &dto.ReplaceRolePermissionsResponse{RoleDetail: roleDetail}, nil
}

func (s *service) ListUsersByRole(ctx context.Context, input *dto.ListUsersByRoleInput, md metadata.RequestMetadata) (*dto.ListUsersByRoleResponse, error) {
	page := int64(1)
	limit := int64(10)
	if input.PaginationRequest != nil {
		if input.PaginationRequest.Page != nil && *input.PaginationRequest.Page > 0 {
			page = *input.PaginationRequest.Page
		}
		if input.PaginationRequest.Limit != nil && *input.PaginationRequest.Limit > 0 {
			limit = *input.PaginationRequest.Limit
		}
	}
	offset := (page - 1) * limit

	users, err := s.repository.ListUsersByRole(ctx, &dto.ListUsersByRoleParams{
		RoleId:      input.RoleId,
		LimitValue:  limit,
		OffsetValue: offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách user theo role")
	}

	total, err := s.repository.CountListUsersByRole(ctx, &dto.CountListUsersByRoleParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm user theo role")
	}

	userResponses := make([]*dto.UserRoleItem, 0, len(users))
	for _, u := range users {
		if u == nil {
			continue
		}
		userResponses = append(userResponses, &dto.UserRoleItem{
			UserId:    u.UserId,
			Email:     u.Email,
			Name:      u.Name,
			Avatar:    u.Avatar,
			RoleId:    u.RoleId,
			RoleCode:  u.RoleCode,
			CreatedAt: &u.CreatedAt,
			UpdatedAt: &u.UpdatedAt,
		})
	}

	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.ListUsersByRoleResponse{
		Users: userResponses,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) AssignUserRole(ctx context.Context, input *dto.AssignUserRoleInput, md metadata.RequestMetadata) (*dto.AssignUserRoleResponse, error) {
	targetRole, err := s.repository.GetRoleById(ctx, &dto.GetRoleByIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return nil, s.grpc.NotFound("Role mới không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra role mới")
	}
	if !targetRole.IsActive {
		return nil, s.grpc.FailedPrecondition("Role mới chưa được kích hoạt")
	}

	currentRole, err := s.repository.GetUserRole(ctx, &dto.GetUserRoleParams{
		UserId: input.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra role hiện tại của user")
	}

	if input.UserId == md.UserId && currentRole.RoleId != input.RoleId {
		return nil, s.grpc.FailedPrecondition("Không thể tự thay đổi role của chính mình")
	}

	if currentRole.RoleCode == superAdminRoleCode && targetRole.Code != superAdminRoleCode {
		count, err := s.repository.CountActiveSuperAdmins(ctx)
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra SUPER_ADMIN cuối cùng")
		}
		if count <= 1 {
			return nil, s.grpc.FailedPrecondition("Không thể hạ quyền SUPER_ADMIN cuối cùng")
		}
	}

	res, err := s.repository.AssignUserRole(ctx, &dto.AssignUserRoleParams{
		UserId: input.UserId,
		RoleId: input.RoleId,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi gán role cho user")
	}

	return &dto.AssignUserRoleResponse{User: &dto.UserRoleItem{
		UserId:    res.UserId,
		Email:     res.Email,
		Name:      res.Name,
		Avatar:    res.Avatar,
		RoleId:    res.RoleId,
		RoleCode:  res.RoleCode,
		CreatedAt: &res.CreatedAt,
		UpdatedAt: &res.UpdatedAt,
	}}, nil
}

func (s *service) GetUserRole(ctx context.Context, input *dto.GetUserRoleInput, md metadata.RequestMetadata) (*dto.GetUserRoleResponse, error) {
	res, err := s.repository.GetUserRole(ctx, &dto.GetUserRoleParams{
		UserId: input.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy role của user")
	}

	return &dto.GetUserRoleResponse{
		UserId:       res.UserId,
		RoleId:       res.RoleId,
		RoleCode:     res.RoleCode,
		RoleIsActive: res.RoleIsActive,
	}, nil
}

func (s *service) GetRolePermissions(ctx context.Context, input *dto.GetRolePermissionsInput, md metadata.RequestMetadata) (*dto.GetRolePermissionsResponse, error) {
	codes, err := s.repository.ListPermissionCodesByRoleId(ctx, &dto.ListPermissionCodesByRoleIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách quyền của role")
	}

	permissions := make([]string, 0, len(codes))
	for _, c := range codes {
		if c == nil {
			continue
		}
		permissions = append(permissions, *c)
	}

	return &dto.GetRolePermissionsResponse{
		RoleId:      input.RoleId,
		Permissions: permissions,
	}, nil
}

func (s *service) CheckRolePermissions(ctx context.Context, input *dto.CheckRolePermissionsInput, md metadata.RequestMetadata) (*dto.CheckRolePermissionsResponse, error) {
	codes, err := s.repository.ListPermissionCodesByRoleId(ctx, &dto.ListPermissionCodesByRoleIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra quyền của role")
	}

	allowedMap := make(map[string]struct{}, len(codes))
	for _, c := range codes {
		if c == nil {
			continue
		}
		allowedMap[*c] = struct{}{}
	}

	missing := make([]string, 0)
	for _, permission := range input.Permissions {
		permission = strings.TrimSpace(strings.ToLower(permission))
		if permission == "" {
			continue
		}
		if _, ok := allowedMap[permission]; !ok {
			missing = append(missing, permission)
		}
	}

	return &dto.CheckRolePermissionsResponse{
		Allowed:            len(missing) == 0,
		MissingPermissions: missing,
	}, nil
}

// invalidateRoleCache deletes the role permission cache for a given role.
// Redis errors are only logged as warnings and do not fail the request.
func (s *service) invalidateRoleCache(ctx context.Context, roleId uuid.UUID) {
	if s.cache == nil {
		return
	}
	if err := s.cache.InvalidateByRoleId(ctx, roleId); err != nil && s.logger != nil {
		s.logger.WarnContext(ctx, "failed to invalidate role permission cache",
			logger.Attr("role_id", roleId.String()),
			logger.Attr("error", err),
		)
	}
}
