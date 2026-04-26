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
		User: &dto.User{
			UserId:        getUserByIdResult.User.UserId,
			Email:         getUserByIdResult.User.Email,
			Name:          getUserByIdResult.User.Name,
			Phone:         getUserByIdResult.User.Phone,
			Avatar:        getUserByIdResult.User.Avatar,
			Gender:        getUserByIdResult.User.Gender,
			DateOfBirth:   getUserByIdResult.User.DateOfBirth,
			EmailVerified: getUserByIdResult.User.EmailVerified,
			PhoneVerified: getUserByIdResult.User.PhoneVerified,
			CreatedAt:     getUserByIdResult.User.CreatedAt,
			UpdatedAt:     getUserByIdResult.User.UpdatedAt,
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
		User: &dto.User{
			UserId:        updateUserByIdResult.User.UserId,
			Email:         updateUserByIdResult.User.Email,
			Name:          updateUserByIdResult.User.Name,
			Phone:         updateUserByIdResult.User.Phone,
			Avatar:        updateUserByIdResult.User.Avatar,
			Gender:        updateUserByIdResult.User.Gender,
			DateOfBirth:   updateUserByIdResult.User.DateOfBirth,
			EmailVerified: updateUserByIdResult.User.EmailVerified,
			PhoneVerified: updateUserByIdResult.User.PhoneVerified,
			CreatedAt:     updateUserByIdResult.User.CreatedAt,
			UpdatedAt:     updateUserByIdResult.User.UpdatedAt,
		},
	}, nil
}

func (s *service) UploadAvatar(ctx context.Context, input *dto.UploadAvatarInput, md metadata.RequestMetadata) (*dto.UploadAvatarResponse, error) {
	// TODO: Upload to Cloudinary and get URL
	// For now, store as base64 data URL or implement Cloudinary later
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
