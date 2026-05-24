package v1

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/cloudinary"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/google/uuid"
)

// AuthCreator tạo auth record (provider local) trong cùng transaction với việc tạo user.
// Implementation thực sự sống ở domain auth/v1 để tránh circular import giữa user và auth.
type AuthCreator interface {
	CreateLocalAuth(ctx context.Context, q sqlc.Querier, userId uuid.UUID, passwordHash string) error
}

type ServiceDeps struct {
	Repository  Repository
	Grpc        *grpc.Error
	Cloudinary  *cloudinary.Client
	Tx          db.TxManager
	Hasher      hasher.PasswordHasher
	AuthCreator AuthCreator
}

type Service interface {
	GetMe(context.Context, metadata.RequestMetadata) (*dto.GetMeResponse, error)
	GetMyPermissions(context.Context, metadata.RequestMetadata) (*dto.GetMyPermissionsResponse, error)
	UpdateMe(context.Context, *dto.UpdateMeInput, metadata.RequestMetadata) (*dto.UpdateMeResponse, error)
	UploadAvatar(context.Context, *dto.UploadAvatarInput, metadata.RequestMetadata) (*dto.UploadAvatarResponse, error)
	ListUsers(context.Context, *dto.ListUsersInput, metadata.RequestMetadata) (*dto.ListUsersResponse, error)
	AdminGetUserById(context.Context, *dto.AdminGetUserByIdInput, metadata.RequestMetadata) (*dto.AdminGetUserByIdResponse, error)
	AdminUpdateUserById(context.Context, *dto.AdminUpdateUserByIdInput, metadata.RequestMetadata) (*dto.AdminUpdateUserByIdResponse, error)
	DeleteUser(context.Context, *dto.DeleteUserInput, metadata.RequestMetadata) error
	AdminCreateUser(context.Context, *dto.AdminCreateUserInput, metadata.RequestMetadata) (*dto.AdminCreateUserResponse, error)
}

type service struct {
	repository  Repository
	grpc        *grpc.Error
	cloudinary  *cloudinary.Client
	tx          db.TxManager
	hasher      hasher.PasswordHasher
	authCreator AuthCreator
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:  deps.Repository,
		grpc:        deps.Grpc,
		cloudinary:  deps.Cloudinary,
		tx:          deps.Tx,
		hasher:      deps.Hasher,
		authCreator: deps.AuthCreator,
	}
}

func (s *service) GetMe(ctx context.Context, md metadata.RequestMetadata) (*dto.GetMeResponse, error) {
	getUserByIdParams := dto.GetUserByIdParams{
		UserId: md.UserId,
	}
	getUserByIdResult, err := s.repository.GetUserById(ctx, &getUserByIdParams)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi truy vấn user")
	}
	return &dto.GetMeResponse{
		User: &dto.UserResponse{
			UserId:        getUserByIdResult.UserId,
			Email:         getUserByIdResult.Email,
			Name:          getUserByIdResult.Name,
			Phone:         getUserByIdResult.Phone,
			Avatar:        getUserByIdResult.Avatar,
			Gender:        getUserByIdResult.Gender,
			DateOfBirth:   getUserByIdResult.DateOfBirth,
			EmailVerified: getUserByIdResult.EmailVerified,
			PhoneVerified: getUserByIdResult.PhoneVerified,
			CreatedAt:     &getUserByIdResult.CreatedAt,
			UpdatedAt:     &getUserByIdResult.UpdatedAt,
			Role: &dto.RoleResponse{
				RoleId: getUserByIdResult.RoleId,
				Name:   getUserByIdResult.RoleName,
				Code:   getUserByIdResult.RoleCode,
			},
		}}, nil
}

func (s *service) UpdateMe(ctx context.Context, input *dto.UpdateMeInput, md metadata.RequestMetadata) (*dto.UpdateMeResponse, error) {
	updateUserParams := dto.UpdateUserByIdParams{
		UserId:      md.UserId,
		Name:        input.Name,
		Phone:       input.Phone,
		Gender:      input.Gender,
		DateOfBirth: input.DateOfBirth,
	}
	updateUserByIdResult, err := s.repository.UpdateUserById(ctx, &updateUserParams)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Không thể cập nhật hồ sơ")
	}

	return &dto.UpdateMeResponse{
		User: &dto.UserResponse{
			UserId:        updateUserByIdResult.UserId,
			Email:         updateUserByIdResult.Email,
			Name:          updateUserByIdResult.Name,
			Phone:         updateUserByIdResult.Phone,
			Avatar:        updateUserByIdResult.Avatar,
			Gender:        updateUserByIdResult.Gender,
			DateOfBirth:   updateUserByIdResult.DateOfBirth,
			EmailVerified: updateUserByIdResult.EmailVerified,
			PhoneVerified: updateUserByIdResult.PhoneVerified,
			CreatedAt:     &updateUserByIdResult.CreatedAt,
			UpdatedAt:     &updateUserByIdResult.UpdatedAt,
		},
	}, nil
}

func (s *service) UploadAvatar(ctx context.Context, input *dto.UploadAvatarInput, md metadata.RequestMetadata) (*dto.UploadAvatarResponse, error) {
	ext := filepath.Ext(input.FileName)
	uniqueName := fmt.Sprintf("%s%s", md.UserId.String(), ext)
	avatarUrl, err := s.cloudinary.Upload(ctx, input.Avatar, "dacn/users/avatars", uniqueName)
	if err != nil {
		return nil, s.grpc.Internal("Không thể upload avatar")
	}

	_, err = s.repository.UpdateUserAvatar(ctx, &dto.UpdateUserAvatarParams{
		UserId: md.UserId,
		Avatar: &avatarUrl,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Không thể cập nhật avatar")
	}

	return &dto.UploadAvatarResponse{
		AvatarUrl: avatarUrl,
	}, nil
}

func (s *service) GetMyPermissions(ctx context.Context, md metadata.RequestMetadata) (*dto.GetMyPermissionsResponse, error) {
	codes, err := s.repository.ListPermissionCodesByRoleId(ctx, md.RoleId)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi truy vấn quyền")
	}
	permissions := make([]string, 0, len(codes))
	for _, c := range codes {
		if c != nil {
			permissions = append(permissions, *c)
		}
	}
	return &dto.GetMyPermissionsResponse{Permissions: permissions}, nil
}

func (s *service) ListUsers(ctx context.Context, input *dto.ListUsersInput, md metadata.RequestMetadata) (*dto.ListUsersResponse, error) {
	limit := input.Pagination.Limit
	if limit == nil || *limit <= 0 {
		limit = new(int64(10))
	}
	page := input.Pagination.Page
	if page == nil || *page <= 0 {
		page = new(int64(1))
	}
	offset := (*page - 1) * *limit

	users, err := s.repository.ListUsers(ctx, &dto.ListUsersParams{
		Search: input.Search,
		RoleId: input.RoleId,
		Limit:  *limit,
		Offset: offset,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi truy vấn danh sách users")
	}

	total, err := s.repository.CountUsers(ctx, &dto.CountUsersParams{
		Search: input.Search,
		RoleId: input.RoleId,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm users")
	}

	userResponses := make([]*dto.UserResponse, len(users))
	for i, u := range users {
		userResponses[i] = &dto.UserResponse{
			UserId:        u.UserId,
			Email:         u.Email,
			Name:          u.Name,
			Phone:         u.Phone,
			Avatar:        u.Avatar,
			Gender:        u.Gender,
			DateOfBirth:   u.DateOfBirth,
			EmailVerified: u.EmailVerified,
			PhoneVerified: u.PhoneVerified,
			Role: &dto.RoleResponse{
				RoleId: u.RoleId,
				Name:   u.RoleName,
				Code:   u.RoleCode,
			},
			CreatedAt: &u.CreatedAt,
			UpdatedAt: &u.UpdatedAt,
		}
	}

	return &dto.ListUsersResponse{
		Users: userResponses,
		Pagination: &sharedDto.PaginationResponse{
			TotalItems:  total,
			TotalPages:  (total + *limit - 1) / *limit,
			PageSize:    *limit,
			CurrentPage: *page,
		},
	}, nil
}

func (s *service) AdminGetUserById(ctx context.Context, input *dto.AdminGetUserByIdInput, md metadata.RequestMetadata) (*dto.AdminGetUserByIdResponse, error) {
	user, err := s.repository.GetUserById(ctx, &dto.GetUserByIdParams{UserId: input.UserId})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi truy vấn user")
	}

	return &dto.AdminGetUserByIdResponse{
		User: &dto.UserResponse{
			UserId:        user.UserId,
			Email:         user.Email,
			Name:          user.Name,
			Phone:         user.Phone,
			Avatar:        user.Avatar,
			Gender:        user.Gender,
			DateOfBirth:   user.DateOfBirth,
			EmailVerified: user.EmailVerified,
			PhoneVerified: user.PhoneVerified,
			CreatedAt:     &user.CreatedAt,
			UpdatedAt:     &user.UpdatedAt,
		},
	}, nil
}

func (s *service) AdminUpdateUserById(ctx context.Context, input *dto.AdminUpdateUserByIdInput, md metadata.RequestMetadata) (*dto.AdminUpdateUserByIdResponse, error) {
	result, err := s.repository.AdminUpdateUserById(ctx, &dto.AdminUpdateUserByIdParams{
		UserId:        input.UserId,
		Name:          input.Name,
		Phone:         input.Phone,
		DateOfBirth:   input.DateOfBirth,
		Gender:        input.Gender,
		EmailVerified: input.EmailVerified,
		PhoneVerified: input.PhoneVerified,
	})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, s.grpc.NotFound("Người dùng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Không thể cập nhật user")
	}

	return &dto.AdminUpdateUserByIdResponse{
		User: &dto.UserResponse{
			UserId:        result.UserId,
			Email:         result.Email,
			Name:          result.Name,
			Phone:         result.Phone,
			Avatar:        result.Avatar,
			Gender:        result.Gender,
			DateOfBirth:   result.DateOfBirth,
			EmailVerified: result.EmailVerified,
			PhoneVerified: result.PhoneVerified,
			CreatedAt:     &result.CreatedAt,
			UpdatedAt:     &result.UpdatedAt,
		},
	}, nil
}

func (s *service) AdminCreateUser(ctx context.Context, input *dto.AdminCreateUserInput, md metadata.RequestMetadata) (*dto.AdminCreateUserResponse, error) {
	passwordHash, err := s.hasher.HashPassword(input.Password)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi băm mật khẩu").WithErr(err).Internal()
	}

	var result *dto.AdminCreateUserResult
	err = s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
		txRepo := NewRepository(q)
		createParams := &dto.AdminCreateUserParams{
			Email:         input.Email,
			RoleId:        input.RoleId,
			Name:          input.Name,
			Phone:         input.Phone,
			DateOfBirth:   input.DateOfBirth,
			Gender:        input.Gender,
			EmailVerified: input.EmailVerified,
			PhoneVerified: input.PhoneVerified,
		}
		createResult, err := txRepo.AdminCreateUser(ctx, createParams)
		if err != nil {
			return err
		}
		if err := s.authCreator.CreateLocalAuth(ctx, q, createResult.UserId, passwordHash); err != nil {
			return err
		}
		result = createResult
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrEmailAlreadyExists) {
			return nil, s.grpc.AlreadyExists("Email đã tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Không thể tạo user")
	}

	return &dto.AdminCreateUserResponse{
		User: &dto.UserResponse{
			UserId:        result.UserId,
			Email:         result.Email,
			Name:          result.Name,
			Phone:         result.Phone,
			Avatar:        result.Avatar,
			Gender:        result.Gender,
			DateOfBirth:   result.DateOfBirth,
			EmailVerified: result.EmailVerified,
			PhoneVerified: result.PhoneVerified,
			Role: &dto.RoleResponse{
				RoleId: result.RoleId,
				Name:   result.RoleName,
				Code:   result.RoleCode,
			},
			CreatedAt: &result.CreatedAt,
			UpdatedAt: &result.UpdatedAt,
		},
	}, nil
}

func (s *service) DeleteUser(ctx context.Context, input *dto.DeleteUserInput, md metadata.RequestMetadata) error {
	err := s.repository.SoftDeleteUser(ctx, &dto.SoftDeleteUserParams{UserId: input.UserId})
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return s.grpc.NotFound("Người dùng không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Không thể xóa user")
	}

	return nil
}
