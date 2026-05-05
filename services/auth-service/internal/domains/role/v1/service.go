package v1

import (
	"context"
	"errors"
	"strings"
	"time"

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

	pagination := normalizePagination(input.PaginationRequest)
	page := max(int64(1), *pagination.Page)
	limit := max(int64(1), *pagination.Limit)
	offset := (page - 1) * limit
	includePermissionCount := boolValue(input.IncludePermissionCount)
	orderDir := orderDirection(pagination.Order)

	roles, err := s.repository.ListRoles(ctx, &dto.ListRolesParams{
		Code:                   input.Code,
		IsActive:               input.IsActive,
		Search:                 pagination.Search,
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
		Search:   pagination.Search,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm danh sách role")
	}

	return &dto.ListRolesResponse{
		Roles: rolesFromListResults(roles),
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages(total, limit),
		},
	}, nil
}

func (s *service) CreateRole(ctx context.Context, input *dto.CreateRoleInput, md metadata.RequestMetadata) (*dto.CreateRoleResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

	permissionIds, err := parseUUIDs(input.PermissionIds)
	if err != nil {
		return nil, s.grpc.InvalidArgument("Permission ID không hợp lệ")
	}

	roleDetail := &dto.RoleDetail{}
	err = s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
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

		roleDetail.Role = roleFromCreateResult(createRoleResult)

		if len(permissionIds) > 0 {
			_, err = roleRepository.AddRolePermissions(ctx, buildAddRolePermissionsParams(createRoleResult.RoleId, permissionIds))
			if err != nil {
				return err
			}
		}

		permissions, err := roleRepository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: createRoleResult.RoleId,
		})
		if err != nil {
			return err
		}
		roleDetail.Permissions = rolePermissionsFromListResults(permissions)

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
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

	roleResult, err := s.repository.GetRoleById(ctx, &dto.GetRoleByIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			return nil, s.grpc.NotFound("Role không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy role")
	}

	roleDetail := &dto.RoleDetail{Role: roleFromGetRoleByIdResult(roleResult)}
	if boolValue(input.IncludePermissions) {
		permissions, err := s.repository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quyền của role")
		}
		roleDetail.Permissions = rolePermissionsFromListResults(permissions)
	}

	return &dto.GetRoleByIdResponse{RoleDetail: roleDetail}, nil
}

func (s *service) UpdateRole(ctx context.Context, input *dto.UpdateRoleInput, md metadata.RequestMetadata) (*dto.UpdateRoleResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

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
	return &dto.UpdateRoleResponse{Role: roleFromUpdateResult(res)}, nil
}

func (s *service) SoftDeleteRole(ctx context.Context, input *dto.SoftDeleteRoleInput, md metadata.RequestMetadata) error {
	if input == nil {
		return s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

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
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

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
	return &dto.RestoreRoleResponse{Role: roleFromRestoreResult(res)}, nil
}

func (s *service) ReplaceRolePermissions(ctx context.Context, input *dto.ReplaceRolePermissionsInput, md metadata.RequestMetadata) (*dto.ReplaceRolePermissionsResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

	permissionIds, err := parseUUIDs(input.PermissionIds)
	if err != nil {
		return nil, s.grpc.InvalidArgument("Permission ID không hợp lệ")
	}

	roleDetail := &dto.RoleDetail{}
	err = s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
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

		roleDetail.Role = roleFromGetRoleByIdResult(roleResult)

		_, err = roleRepository.DeleteRolePermissionsByRoleId(ctx, &dto.DeleteRolePermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return err
		}

		if len(permissionIds) > 0 {
			_, err = roleRepository.AddRolePermissions(ctx, buildAddRolePermissionsParams(input.RoleId, permissionIds))
			if err != nil {
				return err
			}
		}

		permissions, err := roleRepository.ListPermissionsByRoleId(ctx, &dto.ListPermissionsByRoleIdParams{
			RoleId: input.RoleId,
		})
		if err != nil {
			return err
		}
		roleDetail.Permissions = rolePermissionsFromListResults(permissions)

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
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

	pagination := normalizePagination(input.PaginationRequest)
	page := max(int64(1), *pagination.Page)
	limit := max(int64(1), *pagination.Limit)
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

	return &dto.ListUsersByRoleResponse{
		Users: userRoleItemsFromListResults(users),
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages(total, limit),
		},
	}, nil
}

func (s *service) AssignUserRole(ctx context.Context, input *dto.AssignUserRoleInput, md metadata.RequestMetadata) (*dto.AssignUserRoleResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu gán role không hợp lệ")
	}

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

	return &dto.AssignUserRoleResponse{User: userRoleItemFromAssignResult(res)}, nil
}

func (s *service) GetUserRole(ctx context.Context, input *dto.GetUserRoleInput, md metadata.RequestMetadata) (*dto.GetUserRoleResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu user không hợp lệ")
	}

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
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu role không hợp lệ")
	}

	codes, err := s.repository.ListPermissionCodesByRoleId(ctx, &dto.ListPermissionCodesByRoleIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách quyền của role")
	}

	return &dto.GetRolePermissionsResponse{
		RoleId:      input.RoleId,
		Permissions: stringPointersToStrings(codes),
	}, nil
}

func (s *service) CheckRolePermissions(ctx context.Context, input *dto.CheckRolePermissionsInput, md metadata.RequestMetadata) (*dto.CheckRolePermissionsResponse, error) {
	if input == nil {
		return nil, s.grpc.InvalidArgument("Dữ liệu kiểm tra quyền không hợp lệ")
	}

	codes, err := s.repository.ListPermissionCodesByRoleId(ctx, &dto.ListPermissionCodesByRoleIdParams{
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra quyền của role")
	}

	allowedMap := make(map[string]struct{}, len(codes))
	for _, code := range stringPointersToStrings(codes) {
		allowedMap[code] = struct{}{}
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

func parseUUIDs(values []string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func buildAddRolePermissionsParams(roleId uuid.UUID, permissionIds []uuid.UUID) []*dto.AddRolePermissionsParams {
	params := make([]*dto.AddRolePermissionsParams, 0, len(permissionIds))
	for _, permissionId := range permissionIds {
		params = append(params, &dto.AddRolePermissionsParams{
			RoleId:       roleId,
			PermissionId: permissionId,
		})
	}
	return params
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

func boolValue(value *bool) bool {
	return value != nil && *value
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

func stringPointersToStrings(values []*string) []string {
	if values == nil {
		return []string{}
	}

	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == nil {
			continue
		}
		result = append(result, *value)
	}

	return result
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

func roleFromCreateResult(source *dto.CreateRoleResult) *dto.Role {
	if source == nil {
		return nil
	}
	return &dto.Role{
		RoleId:      source.RoleId,
		Code:        source.Code,
		Name:        source.Name,
		Description: source.Description,
		IsSystem:    source.IsSystem,
		IsActive:    source.IsActive,
		CreatedAt:   timePtr(source.CreatedAt),
		UpdatedAt:   timePtr(source.UpdatedAt),
		DeletedAt:   source.DeletedAt,
		CreatedBy:   uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:   uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:   uuidPtrToStringPtr(source.DeletedBy),
	}
}

func roleFromGetRoleByIdResult(source *dto.GetRoleByIdResult) *dto.Role {
	if source == nil {
		return nil
	}
	return &dto.Role{
		RoleId:      source.RoleId,
		Code:        source.Code,
		Name:        source.Name,
		Description: source.Description,
		IsSystem:    source.IsSystem,
		IsActive:    source.IsActive,
		CreatedAt:   timePtr(source.CreatedAt),
		UpdatedAt:   timePtr(source.UpdatedAt),
		DeletedAt:   source.DeletedAt,
		CreatedBy:   uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:   uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:   uuidPtrToStringPtr(source.DeletedBy),
	}
}

func roleFromUpdateResult(source *dto.UpdateRoleResult) *dto.Role {
	if source == nil {
		return nil
	}
	return &dto.Role{
		RoleId:      source.RoleId,
		Code:        source.Code,
		Name:        source.Name,
		Description: source.Description,
		IsSystem:    source.IsSystem,
		IsActive:    source.IsActive,
		CreatedAt:   timePtr(source.CreatedAt),
		UpdatedAt:   timePtr(source.UpdatedAt),
		DeletedAt:   source.DeletedAt,
		CreatedBy:   uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:   uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:   uuidPtrToStringPtr(source.DeletedBy),
	}
}

func roleFromRestoreResult(source *dto.RestoreRoleResult) *dto.Role {
	if source == nil {
		return nil
	}
	return &dto.Role{
		RoleId:      source.RoleId,
		Code:        source.Code,
		Name:        source.Name,
		Description: source.Description,
		IsSystem:    source.IsSystem,
		IsActive:    source.IsActive,
		CreatedAt:   timePtr(source.CreatedAt),
		UpdatedAt:   timePtr(source.UpdatedAt),
		DeletedAt:   source.DeletedAt,
		CreatedBy:   uuidPtrToStringPtr(source.CreatedBy),
		UpdatedBy:   uuidPtrToStringPtr(source.UpdatedBy),
		DeletedBy:   uuidPtrToStringPtr(source.DeletedBy),
	}
}

func rolesFromListResults(sources []*dto.ListRolesResult) []*dto.Role {
	if sources == nil {
		return []*dto.Role{}
	}

	roles := make([]*dto.Role, 0, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		roles = append(roles, &dto.Role{
			RoleId:          source.RoleId,
			Code:            source.Code,
			Name:            source.Name,
			Description:     source.Description,
			IsSystem:        source.IsSystem,
			IsActive:        source.IsActive,
			CreatedAt:       timePtr(source.CreatedAt),
			UpdatedAt:       timePtr(source.UpdatedAt),
			DeletedAt:       source.DeletedAt,
			CreatedBy:       uuidPtrToStringPtr(source.CreatedBy),
			UpdatedBy:       uuidPtrToStringPtr(source.UpdatedBy),
			DeletedBy:       uuidPtrToStringPtr(source.DeletedBy),
			PermissionCount: source.PermissionCount,
		})
	}

	return roles
}

func rolePermissionsFromListResults(sources []*dto.ListPermissionsByRoleIdResult) []*dto.RolePermission {
	if sources == nil {
		return []*dto.RolePermission{}
	}

	permissions := make([]*dto.RolePermission, 0, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		permissions = append(permissions, &dto.RolePermission{
			PermissionId: source.PermissionId,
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
		})
	}

	return permissions
}

func userRoleItemsFromListResults(sources []*dto.ListUsersByRoleResult) []*dto.UserRoleItem {
	if sources == nil {
		return []*dto.UserRoleItem{}
	}

	users := make([]*dto.UserRoleItem, 0, len(sources))
	for _, source := range sources {
		if source == nil {
			continue
		}
		users = append(users, &dto.UserRoleItem{
			UserId:    source.UserId,
			Email:     source.Email,
			Name:      source.Name,
			Avatar:    source.Avatar,
			RoleId:    source.RoleId,
			RoleCode:  source.RoleCode,
			CreatedAt: timePtr(source.CreatedAt),
			UpdatedAt: timePtr(source.UpdatedAt),
		})
	}

	return users
}

func userRoleItemFromAssignResult(source *dto.AssignUserRoleResult) *dto.UserRoleItem {
	if source == nil {
		return nil
	}
	return &dto.UserRoleItem{
		UserId:    source.UserId,
		Email:     source.Email,
		Name:      source.Name,
		Avatar:    source.Avatar,
		RoleId:    source.RoleId,
		RoleCode:  source.RoleCode,
		CreatedAt: timePtr(source.CreatedAt),
		UpdatedAt: timePtr(source.UpdatedAt),
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
