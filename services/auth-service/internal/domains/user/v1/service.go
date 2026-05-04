package v1

import (
	"context"
	"errors"
	"strings"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
)

type ServiceDeps struct {
	UserRepository Repository

	Grpc *grpc.Error
}

type Service interface {
	GetMe(context.Context, metadata.RequestMetadata) (*dto.GetMeResponse, error)
	GetMyPermissions(context.Context, metadata.RequestMetadata) (*dto.GetMyPermissionsResponse, error)
	UpdateMe(context.Context, *dto.UpdateMeInput, metadata.RequestMetadata) (*dto.UpdateMeResponse, error)
	UploadAvatar(context.Context, *dto.UploadAvatarInput, metadata.RequestMetadata) (*dto.UploadAvatarResponse, error)
}

type service struct {
	userRepository Repository
	grpc           *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		userRepository: deps.UserRepository,
		grpc:           deps.Grpc,
	}
}

func (s *service) GetMe(ctx context.Context, md metadata.RequestMetadata) (*dto.GetMeResponse, error) {
	getUserByIdParams := dto.GetUserByIdParams{
		UserId: md.UserId,
	}
	getUserByIdResult, err := s.userRepository.GetUserById(ctx, &getUserByIdParams)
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
	updateUserByIdResult, err := s.userRepository.UpdateUserById(ctx, &updateUserParams)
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
	// TODO: Upload to Cloudinary and get Url
	// For now, store as base64 data Url or implement Cloudinary later
	var builder strings.Builder

	builder.WriteString("https://placehold.co/200x200/0891B2/FFF/WebP?text=")
	for _, r := range input.FileName {
		builder.WriteString(string(r))
		break
	}

	avatarUrl := builder.String()

	_, err := s.userRepository.UpdateUserAvatar(ctx, &dto.UpdateUserAvatarParams{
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
	codes, err := s.userRepository.ListPermissionCodesByRoleId(ctx, md.RoleId)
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
