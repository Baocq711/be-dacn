package v1

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/permission/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	grpcError "github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	PermissionRepository Repository
	Grpc                 *grpcError.Error
	Cache                *cache.RolePermissionCache
	Logger               *logger.Logger
}

type Service interface {
	ListPermissions(context.Context, *dto.ListPermissionsInput) (*dto.ListPermissionsResponse, error)
	CreatePermission(context.Context, *dto.CreatePermissionInput, metadata.RequestMetadata) (*dto.CreatePermissionResponse, error)
	GetPermissionById(context.Context, *dto.GetPermissionByIdInput) (*dto.GetPermissionByIdResponse, error)
	UpdatePermission(context.Context, *dto.UpdatePermissionInput, metadata.RequestMetadata) (*dto.UpdatePermissionResponse, error)
	SoftDeletePermission(context.Context, *dto.SoftDeletePermissionInput, metadata.RequestMetadata) error
	RestorePermission(context.Context, *dto.RestorePermissionInput, metadata.RequestMetadata) (*dto.RestorePermissionResponse, error)
	GetPermissionsByCodes(context.Context, *dto.GetPermissionsByCodesInput) (*dto.GetPermissionsByCodesResponse, error)
}

type service struct {
	permissionRepository Repository
	grpc                 *grpcError.Error
	cache                *cache.RolePermissionCache
	logger               *logger.Logger
}

func NewService(deps ServiceDeps) Service {
	var log *logger.Logger
	if deps.Logger != nil {
		log = deps.Logger.WithComponent("PermissionService")
	}
	return &service{
		permissionRepository: deps.PermissionRepository,
		grpc:                 deps.Grpc,
		cache:                deps.Cache,
		logger:               log,
	}
}

func (s *service) ListPermissions(ctx context.Context, input *dto.ListPermissionsInput) (*dto.ListPermissionsResponse, error) {
	if input == nil {
		input = &dto.ListPermissionsInput{}
	}

	pagination := normalizePagination(input.PaginationRequest)
	page := max(int64(1), *pagination.Page)
	limit := max(int64(1), *pagination.Limit)
	offset := (page - 1) * limit
	orderDir := orderDirection(pagination.Order)

	permissions, err := s.permissionRepository.ListPermissions(ctx, &dto.ListPermissionsParams{
		Resource:    input.Resource,
		Action:      input.Action,
		Code:        input.Code,
		IsActive:    input.IsActive,
		Search:      pagination.Search,
		OrderBy:     "created_at",
		OrderDir:    orderDir,
		LimitValue:  limit,
		OffsetValue: offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách quyền")
	}

	total, err := s.permissionRepository.CountPermissions(ctx, &dto.CountPermissionsParams{
		Resource: input.Resource,
		Action:   input.Action,
		Code:     input.Code,
		IsActive: input.IsActive,
		Search:   pagination.Search,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách quyền")
	}

	return &dto.ListPermissionsResponse{
		Permissions: permissionsFromListResults(permissions),
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages(total, limit),
		},
	}, nil
}

func (s *service) CreatePermission(ctx context.Context, input *dto.CreatePermissionInput, md metadata.RequestMetadata) (*dto.CreatePermissionResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	createdBy := md.UserId
	res, err := s.permissionRepository.CreatePermission(ctx, &dto.CreatePermissionParams{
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

	return &dto.CreatePermissionResponse{
		Permission: permissionFromCreateResult(res),
	}, nil
}

func (s *service) GetPermissionById(ctx context.Context, input *dto.GetPermissionByIdInput) (*dto.GetPermissionByIdResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	res, err := s.permissionRepository.GetPermissionById(ctx, &dto.GetPermissionByIdParams{
		PermissionId: input.PermissionId,
	})
	if err != nil {
		if errors.Is(err, ErrPermissionNotFound) {
			return nil, s.grpc.NotFound("Quyền không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền")
	}

	return &dto.GetPermissionByIdResponse{
		Permission: permissionFromGetByIdResult(res),
	}, nil
}

func (s *service) UpdatePermission(ctx context.Context, input *dto.UpdatePermissionInput, md metadata.RequestMetadata) (*dto.UpdatePermissionResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	updatedBy := md.UserId
	res, err := s.permissionRepository.UpdatePermission(ctx, &dto.UpdatePermissionParams{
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
	return &dto.UpdatePermissionResponse{
		Permission: permissionFromUpdateResult(res),
	}, nil
}

func (s *service) SoftDeletePermission(ctx context.Context, input *dto.SoftDeletePermissionInput, md metadata.RequestMetadata) error {
	if input == nil {
		return s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	permission, err := s.permissionRepository.GetPermissionById(ctx, &dto.GetPermissionByIdParams{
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
	_, err = s.permissionRepository.SoftDeletePermission(ctx, &dto.SoftDeletePermissionParams{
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
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	updatedBy := md.UserId
	res, err := s.permissionRepository.RestorePermission(ctx, &dto.RestorePermissionParams{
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
	return &dto.RestorePermissionResponse{
		Permission: permissionFromRestoreResult(res),
	}, nil
}

func (s *service) GetPermissionsByCodes(ctx context.Context, input *dto.GetPermissionsByCodesInput) (*dto.GetPermissionsByCodesResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu quyền không hợp lệ")
	}

	res, err := s.permissionRepository.GetPermissionsByCodes(ctx, &dto.GetPermissionsByCodesParams{
		Codes: input.Codes,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền theo mã")
	}

	return &dto.GetPermissionsByCodesResponse{
		Permissions: permissionsFromGetByCodesResults(res),
	}, nil
}

func normalizePagination(pagination *sharedDto.PaginationRequest) *sharedDto.PaginationRequest {
	if pagination == nil {
		pagination = &sharedDto.PaginationRequest{}
	}
	if pagination.Page == nil {
		page := int64(1)
		pagination.Page = &page
	}
	if pagination.Limit == nil {
		limit := int64(10)
		pagination.Limit = &limit
	}
	return pagination
}

func orderDirection(order *sharedDto.Order) string {
	if order == nil {
		return "desc"
	}

	switch strings.ToLower(order.String()) {
	case "asc":
		return "asc"
	default:
		return "desc"
	}
}

func totalPages(total, limit int64) int64 {
	if limit <= 0 {
		return 0
	}
	return (total + limit - 1) / limit
}

func timePtr(value time.Time) *time.Time {
	return &value
}

func uuidPtrToStringPtr(value *uuid.UUID) *string {
	if value == nil {
		return nil
	}
	str := value.String()
	return &str
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func permissionFromCreateResult(source *dto.CreatePermissionResult) *dto.PermissionResponse {
	if source == nil {
		return nil
	}
	return &dto.PermissionResponse{
		PermissionId: source.PermissionId.String(),
		Code:         stringValue(source.Code),
		Resource:     source.Resource,
		Action:       source.Action,
		Name:         source.Name,
		Description:  source.Description,
		IsSystem:     source.IsSystem,
		IsActive:     source.IsActive,
		CreatedAt:    timePtr(source.CreatedAt),
		UpdatedAt:    timePtr(source.UpdatedAt),
		DeletedAt:    source.DeletedAt,
		CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
	}
}

func permissionFromGetByIdResult(source *dto.GetPermissionByIdResult) *dto.PermissionResponse {
	if source == nil {
		return nil
	}
	return &dto.PermissionResponse{
		PermissionId: source.PermissionId.String(),
		Code:         stringValue(source.Code),
		Resource:     source.Resource,
		Action:       source.Action,
		Name:         source.Name,
		Description:  source.Description,
		IsSystem:     source.IsSystem,
		IsActive:     source.IsActive,
		CreatedAt:    timePtr(source.CreatedAt),
		UpdatedAt:    timePtr(source.UpdatedAt),
		DeletedAt:    source.DeletedAt,
		CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
	}
}

func permissionFromUpdateResult(source *dto.UpdatePermissionResult) *dto.PermissionResponse {
	if source == nil {
		return nil
	}
	return &dto.PermissionResponse{
		PermissionId: source.PermissionId.String(),
		Code:         stringValue(source.Code),
		Resource:     source.Resource,
		Action:       source.Action,
		Name:         source.Name,
		Description:  source.Description,
		IsSystem:     source.IsSystem,
		IsActive:     source.IsActive,
		CreatedAt:    timePtr(source.CreatedAt),
		UpdatedAt:    timePtr(source.UpdatedAt),
		DeletedAt:    source.DeletedAt,
		CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
	}
}

func permissionFromRestoreResult(source *dto.RestorePermissionResult) *dto.PermissionResponse {
	if source == nil {
		return nil
	}
	return &dto.PermissionResponse{
		PermissionId: source.PermissionId.String(),
		Code:         stringValue(source.Code),
		Resource:     source.Resource,
		Action:       source.Action,
		Name:         source.Name,
		Description:  source.Description,
		IsSystem:     source.IsSystem,
		IsActive:     source.IsActive,
		CreatedAt:    timePtr(source.CreatedAt),
		UpdatedAt:    timePtr(source.UpdatedAt),
		DeletedAt:    source.DeletedAt,
		CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
	}
}

func permissionsFromListResults(sources []*dto.ListPermissionsResult) []*dto.PermissionResponse {
	if sources == nil {
		return []*dto.PermissionResponse{}
	}

	permissions := make([]*dto.PermissionResponse, 0, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		permissions = append(permissions, &dto.PermissionResponse{
			PermissionId: source.PermissionId.String(),
			Code:         stringValue(source.Code),
			Resource:     source.Resource,
			Action:       source.Action,
			Name:         source.Name,
			Description:  source.Description,
			IsSystem:     source.IsSystem,
			IsActive:     source.IsActive,
			CreatedAt:    timePtr(source.CreatedAt),
			UpdatedAt:    timePtr(source.UpdatedAt),
			DeletedAt:    source.DeletedAt,
			CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
			UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
			DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
		})
	}

	return permissions
}

func permissionsFromGetByCodesResults(sources []*dto.GetPermissionsByCodesResult) []*dto.PermissionResponse {
	if sources == nil {
		return []*dto.PermissionResponse{}
	}

	permissions := make([]*dto.PermissionResponse, 0, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		permissions = append(permissions, &dto.PermissionResponse{
			PermissionId: source.PermissionId.String(),
			Code:         stringValue(source.Code),
			Resource:     source.Resource,
			Action:       source.Action,
			Name:         source.Name,
			Description:  source.Description,
			IsSystem:     source.IsSystem,
			IsActive:     source.IsActive,
			CreatedAt:    timePtr(source.CreatedAt),
			UpdatedAt:    timePtr(source.UpdatedAt),
			DeletedAt:    source.DeletedAt,
			CreatedBy:    uuidPtrToStringPtr(source.CreatedBy),
			UpdatedBy:    uuidPtrToStringPtr(source.UpdatedBy),
			DeletedBy:    uuidPtrToStringPtr(source.DeletedBy),
		})
	}

	return permissions
}

// invalidatePermissionCache fetches all role IDs that have the given permission
// and deletes their cached permission sets. Redis errors are only logged as warnings.
func (s *service) invalidatePermissionCache(ctx context.Context, permissionId uuid.UUID) {
	if s.cache == nil {
		return
	}
	roleIds, err := s.permissionRepository.ListRoleIdsByPermissionId(ctx, &dto.ListRoleIdsByPermissionIdParams{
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
