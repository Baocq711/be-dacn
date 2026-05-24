package v1

import (
	"context"
	"errors"
	"strings"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	Repository Repository
	Grpc       *grpcError.Error
	Cache      *cache.RolePermissionCache
	Logger     *logger.Logger
}

type Service interface {
	ListPermissions(context.Context, *dto.ListPermissionsInput, metadata.RequestMetadata) (*dto.ListPermissionsResponse, error)
	CreatePermission(context.Context, *dto.CreatePermissionInput, metadata.RequestMetadata) (*dto.CreatePermissionResponse, error)
	GetPermissionById(context.Context, *dto.GetPermissionByIdInput, metadata.RequestMetadata) (*dto.GetPermissionByIdResponse, error)
	UpdatePermission(context.Context, *dto.UpdatePermissionInput, metadata.RequestMetadata) (*dto.UpdatePermissionResponse, error)
	SoftDeletePermission(context.Context, *dto.SoftDeletePermissionInput, metadata.RequestMetadata) error
	RestorePermission(context.Context, *dto.RestorePermissionInput, metadata.RequestMetadata) (*dto.RestorePermissionResponse, error)
	GetPermissionsByCodes(context.Context, *dto.GetPermissionsByCodesInput, metadata.RequestMetadata) (*dto.GetPermissionsByCodesResponse, error)
}

type service struct {
	repository Repository
	grpc       *grpcError.Error
	cache      *cache.RolePermissionCache
	logger     *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	var log *logger.Logger
	if deps.Logger != nil {
		log = deps.Logger.WithComponent("PermissionService")
	}
	return &service{
		repository: deps.Repository,
		grpc:       deps.Grpc,
		cache:      deps.Cache,
		logger:     log,
	}
}

func (s *service) ListPermissions(ctx context.Context, input *dto.ListPermissionsInput, md metadata.RequestMetadata) (*dto.ListPermissionsResponse, error) {
	if input == nil {
		input = &dto.ListPermissionsInput{}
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

	permissions, err := s.repository.ListPermissions(ctx, &dto.ListPermissionsParams{
		Resource:    input.Resource,
		Action:      input.Action,
		Code:        input.Code,
		IsActive:    input.IsActive,
		Search:      search,
		OrderBy:     "created_at",
		OrderDir:    orderDir,
		LimitValue:  limit,
		OffsetValue: offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách quyền")
	}

	total, err := s.repository.CountPermissions(ctx, &dto.CountPermissionsParams{
		Resource: input.Resource,
		Action:   input.Action,
		Code:     input.Code,
		IsActive: input.IsActive,
		Search:   search,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách quyền")
	}

	permissionResponses := make([]*dto.PermissionResponse, 0, len(permissions))
	for _, p := range permissions {
		if p == nil {
			continue
		}
		code := ""
		if p.Code != nil {
			code = *p.Code
		}
		var createdBy, updatedBy, deletedBy *string
		if p.CreatedBy != nil {
			str := p.CreatedBy.String()
			createdBy = &str
		}
		if p.UpdatedBy != nil {
			str := p.UpdatedBy.String()
			updatedBy = &str
		}
		if p.DeletedBy != nil {
			str := p.DeletedBy.String()
			deletedBy = &str
		}
		permissionResponses = append(permissionResponses, &dto.PermissionResponse{
			PermissionId: p.PermissionId.String(),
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
			CreatedBy:    createdBy,
			UpdatedBy:    updatedBy,
			DeletedBy:    deletedBy,
		})
	}

	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &dto.ListPermissionsResponse{
		Permissions: permissionResponses,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) CreatePermission(ctx context.Context, input *dto.CreatePermissionInput, md metadata.RequestMetadata) (*dto.CreatePermissionResponse, error) {
	createdBy := md.UserId
	res, err := s.repository.CreatePermission(ctx, &dto.CreatePermissionParams{
		Resource:    input.Resource,
		Action:      input.Action,
		Name:        input.Name,
		Description: input.Description,
		IsSystem:    false,
		IsActive:    input.IsActive,
		CreatedBy:   &createdBy,
		UpdatedBy:   &createdBy,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionCodeAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Mã quyền đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo quyền")
	}

	code := ""
	if res.Code != nil {
		code = *res.Code
	}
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
	return &dto.CreatePermissionResponse{
		Permission: &dto.PermissionResponse{
			PermissionId: res.PermissionId.String(),
			Code:         code,
			Resource:     res.Resource,
			Action:       res.Action,
			Name:         res.Name,
			Description:  res.Description,
			IsSystem:     res.IsSystem,
			IsActive:     res.IsActive,
			CreatedAt:    &res.CreatedAt,
			UpdatedAt:    &res.UpdatedAt,
			DeletedAt:    res.DeletedAt,
			CreatedBy:    createdByStr,
			UpdatedBy:    updatedByStr,
			DeletedBy:    deletedByStr,
		},
	}, nil
}

func (s *service) GetPermissionById(ctx context.Context, input *dto.GetPermissionByIdInput, md metadata.RequestMetadata) (*dto.GetPermissionByIdResponse, error) {
	res, err := s.repository.GetPermissionById(ctx, &dto.GetPermissionByIdParams{
		PermissionId: input.PermissionId,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return nil, s.grpc.NotFound("Quyền không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền")
	}

	code := ""
	if res.Code != nil {
		code = *res.Code
	}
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
	return &dto.GetPermissionByIdResponse{
		Permission: &dto.PermissionResponse{
			PermissionId: res.PermissionId.String(),
			Code:         code,
			Resource:     res.Resource,
			Action:       res.Action,
			Name:         res.Name,
			Description:  res.Description,
			IsSystem:     res.IsSystem,
			IsActive:     res.IsActive,
			CreatedAt:    &res.CreatedAt,
			UpdatedAt:    &res.UpdatedAt,
			DeletedAt:    res.DeletedAt,
			CreatedBy:    createdByStr,
			UpdatedBy:    updatedByStr,
			DeletedBy:    deletedByStr,
		},
	}, nil
}

func (s *service) UpdatePermission(ctx context.Context, input *dto.UpdatePermissionInput, md metadata.RequestMetadata) (*dto.UpdatePermissionResponse, error) {
	updatedBy := md.UserId
	res, err := s.repository.UpdatePermission(ctx, &dto.UpdatePermissionParams{
		PermissionId: input.PermissionId,
		Name:         input.Name,
		Description:  input.Description,
		IsActive:     input.IsActive,
		UpdatedBy:    &updatedBy,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return nil, s.grpc.NotFound("Quyền không tồn tại hoặc là quyền hệ thống không thể cập nhật")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật quyền")
	}

	s.invalidatePermissionCache(ctx, input.PermissionId)

	code := ""
	if res.Code != nil {
		code = *res.Code
	}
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
	return &dto.UpdatePermissionResponse{
		Permission: &dto.PermissionResponse{
			PermissionId: res.PermissionId.String(),
			Code:         code,
			Resource:     res.Resource,
			Action:       res.Action,
			Name:         res.Name,
			Description:  res.Description,
			IsSystem:     res.IsSystem,
			IsActive:     res.IsActive,
			CreatedAt:    &res.CreatedAt,
			UpdatedAt:    &res.UpdatedAt,
			DeletedAt:    res.DeletedAt,
			CreatedBy:    createdByStr,
			UpdatedBy:    updatedByStr,
			DeletedBy:    deletedByStr,
		},
	}, nil
}

func (s *service) SoftDeletePermission(ctx context.Context, input *dto.SoftDeletePermissionInput, md metadata.RequestMetadata) error {
	permission, err := s.repository.GetPermissionById(ctx, &dto.GetPermissionByIdParams{
		PermissionId: input.PermissionId,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return s.grpc.NotFound("Quyền không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra quyền")
	}
	if permission.IsSystem {
		return s.grpc.PermissionDenied("Quyền hệ thống không thể xóa")
	}

	deletedBy := md.UserId
	_, err = s.repository.SoftDeletePermission(ctx, &dto.SoftDeletePermissionParams{
		PermissionId: input.PermissionId,
		DeletedBy:    &deletedBy,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return s.grpc.NotFound("Quyền không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi xóa quyền")
	}

	s.invalidatePermissionCache(ctx, input.PermissionId)
	return nil
}

func (s *service) RestorePermission(ctx context.Context, input *dto.RestorePermissionInput, md metadata.RequestMetadata) (*dto.RestorePermissionResponse, error) {
	updatedBy := md.UserId
	res, err := s.repository.RestorePermission(ctx, &dto.RestorePermissionParams{
		PermissionId: input.PermissionId,
		UpdatedBy:    &updatedBy,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return nil, s.grpc.NotFound("Quyền không tồn tại hoặc chưa bị xóa")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi khôi phục quyền")
	}

	s.invalidatePermissionCache(ctx, input.PermissionId)

	code := ""
	if res.Code != nil {
		code = *res.Code
	}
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
	return &dto.RestorePermissionResponse{
		Permission: &dto.PermissionResponse{
			PermissionId: res.PermissionId.String(),
			Code:         code,
			Resource:     res.Resource,
			Action:       res.Action,
			Name:         res.Name,
			Description:  res.Description,
			IsSystem:     res.IsSystem,
			IsActive:     res.IsActive,
			CreatedAt:    &res.CreatedAt,
			UpdatedAt:    &res.UpdatedAt,
			DeletedAt:    res.DeletedAt,
			CreatedBy:    createdByStr,
			UpdatedBy:    updatedByStr,
			DeletedBy:    deletedByStr,
		},
	}, nil
}

func (s *service) GetPermissionsByCodes(ctx context.Context, input *dto.GetPermissionsByCodesInput, md metadata.RequestMetadata) (*dto.GetPermissionsByCodesResponse, error) {
	res, err := s.repository.GetPermissionsByCodes(ctx, &dto.GetPermissionsByCodesParams{
		Codes: input.Codes,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền theo mã")
	}

	permissions := make([]*dto.PermissionResponse, 0, len(res))
	for _, p := range res {
		if p == nil {
			continue
		}
		code := ""
		if p.Code != nil {
			code = *p.Code
		}
		var createdBy, updatedBy, deletedBy *string
		if p.CreatedBy != nil {
			str := p.CreatedBy.String()
			createdBy = &str
		}
		if p.UpdatedBy != nil {
			str := p.UpdatedBy.String()
			updatedBy = &str
		}
		if p.DeletedBy != nil {
			str := p.DeletedBy.String()
			deletedBy = &str
		}
		permissions = append(permissions, &dto.PermissionResponse{
			PermissionId: p.PermissionId.String(),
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
			CreatedBy:    createdBy,
			UpdatedBy:    updatedBy,
			DeletedBy:    deletedBy,
		})
	}

	return &dto.GetPermissionsByCodesResponse{
		Permissions: permissions,
	}, nil
}

// invalidatePermissionCache fetches all role IDs that have the given permission
// and deletes their cached permission sets. Redis errors are only logged as warnings.
func (s *service) invalidatePermissionCache(ctx context.Context, permissionId uuid.UUID) {
	if s.cache == nil {
		return
	}
	roleIds, err := s.repository.ListRoleIdsByPermissionId(ctx, &dto.ListRoleIdsByPermissionIdParams{
		PermissionId: permissionId,
	})
	if err != nil {
		if s.logger != nil {
			s.logger.WarnContext(ctx, "failed to list role ids for cache invalidation",
				logger.Attr("permission_id", permissionId.String()),
				logger.Attr("error", err),
			)
		}
		return
	}
	if err := s.cache.InvalidateByRoleIds(ctx, roleIds); err != nil && s.logger != nil {
		s.logger.WarnContext(ctx, "failed to invalidate role permission cache",
			logger.Attr("permission_id", permissionId.String()),
			logger.Attr("error", err),
		)
	}
}
