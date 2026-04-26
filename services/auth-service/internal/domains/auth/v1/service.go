package v1

import (
	"context"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/auth-service/config"
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/nats"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	userV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1"
	userDtoV1 "github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/platform/cache"
	"github.com/google/uuid"

	"github.com/Baocq711/be-dacn/auth-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/otp"
)

type ServiceDeps struct {
	UserRepository userV1.Repository
	AuthRepository Repository
	Cache          *cache.RefreshTokenCache

	Env       *config.Env
	Grpc      *grpc.Error
	Hasher    hasher.PasswordHasher
	Logger    *logger.Logger
	Publisher nats.Publisher
	Token     token.Generator
	Tx        db.TxManager
}

type Service interface {
	SignIn(context.Context, *dto.SignInInput, metadata.RequestMetadata) (*dto.SignInResponse, error)
	SignUp(context.Context, *dto.SignUpInput, metadata.RequestMetadata) error
	SendSignUpOtp(context.Context, *dto.SendSignUpOtpInput, metadata.RequestMetadata) error
	SignOut(context.Context, *dto.SignOutInput, metadata.RequestMetadata) error
	RefreshToken(context.Context, *dto.RefreshTokenInput, metadata.RequestMetadata) (*dto.RefreshTokenResponse, error)
	ChangePassword(context.Context, *dto.ChangePasswordInput, metadata.RequestMetadata) error
}

type service struct {
	userRepository userV1.Repository
	authRepository Repository
	cache          *cache.RefreshTokenCache

	env       *config.Env
	grpc      *grpc.Error
	hasher    hasher.PasswordHasher
	log       *logger.Logger
	publisher nats.Publisher
	token     token.Generator
	tx        db.TxManager
}

func NewService(deps ServiceDeps) Service {
	return &service{
		userRepository: deps.UserRepository,
		authRepository: deps.AuthRepository,
		cache:          deps.Cache,
		env:            deps.Env,
		hasher:         deps.Hasher,
		log:            deps.Logger,
		grpc:           deps.Grpc,
		publisher:      deps.Publisher,
		token:          deps.Token,
		tx:             deps.Tx,
	}
}

func (s *service) SignIn(ctx context.Context, input *dto.SignInInput, md metadata.RequestMetadata) (*dto.SignInResponse, error) {
	findAuthByEmailParams := dto.GetAuthByEmailParams{
		Email:    input.Email,
		Provider: enum.AuthProviderLOCAL,
	}
	user, err := s.authRepository.GetAuthByEmail(ctx, &findAuthByEmailParams)
	if err != nil {
		if !errors.Is(err, ErrAuthNotFound) {
			return nil, s.grpc.WithLoggerMessage("Lỗi khi truy vấn auth").WithErr(err).Internal()
		}
		return nil, s.grpc.Unauthenticated("Email hoặc mật khẩu không đúng")
	}

	if ok, err := s.hasher.ComparePassword(input.Password, *user.PasswordHash); !ok {
		if err != nil {
			return nil, s.grpc.WithLoggerMessage("Lỗi khi so sánh mật khẩu").WithErr(err).Internal()
		}
		return nil, s.grpc.Unauthenticated("Email hoặc mật khẩu không đúng")
	}

	accessTokenParams := token.AccessTokenParams{
		UserId: user.UserId,
		AuthId: user.AuthId,
		RoleId: user.RoleId,
	}
	accessToken, claims, err := s.token.GenerateAccessToken(accessTokenParams)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo access token").WithErr(err).Internal()
	}

	createRefreshToken := dto.CreateRefreshTokenParams{
		AuthId:    user.AuthId,
		ExpiresAt: time.Now().Add(s.env.RefreshTokenExpire),
	}
	createRefreshTokenResult, err := s.authRepository.CreateRefreshToken(ctx, &createRefreshToken)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo refresh token").WithErr(err).Internal()
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, createRefreshTokenResult.RefreshTokenId, &cache.RefreshTokenData{
			AuthId: user.AuthId,
			UserId: user.UserId,
			RoleId: user.RoleId,
		}, s.env.RefreshTokenExpire)
	}

	res := dto.SignInResponse{
		AccessToken:           accessToken,
		RefreshToken:          createRefreshTokenResult.RefreshTokenId.String(),
		AccessTokenExpiresAt:  claims.ExpiresAt,
		RefreshTokenExpiresAt: createRefreshTokenResult.ExpiresAt,
	}
	return &res, nil
}

func (s *service) SignUp(ctx context.Context, input *dto.SignUpInput, md metadata.RequestMetadata) error {
	getOTPByEmailParams := dto.GetOtpByEmailAndTypeParams{
		Email: input.Email,
		Type:  enum.OtpTypeSIGN_UP,
	}
	getOTPByEmailRow, err := s.authRepository.GetOtpByEmailAndType(ctx, &getOTPByEmailParams)
	if err != nil {
		if !errors.Is(err, ErrOtpNotFound) {
			return s.grpc.WithLoggerMessage("Lỗi khi truy vấn OTP").WithErr(err).Internal()
		}
		return s.grpc.Unauthenticated("OTP không tồn tại")
	}

	if ok, err := s.hasher.ComparePassword(input.Otp, getOTPByEmailRow.Otp); !ok {
		if err != nil {
			return s.grpc.WithLoggerMessage("Lỗi khi so sánh OTP").WithErr(err).Internal()
		}
		updateFailedAttemptsOTPById := dto.UpdateFailedAttemptsOtpByIdParams{
			OtpId: getOTPByEmailRow.OtpId,
		}
		s.authRepository.UpdateFailedAttemptsOtpById(ctx, &updateFailedAttemptsOTPById)
		return s.grpc.AsWarn().WithLoggerMessage("Nhập sai OTP").Unauthenticated("OTP không đúng")
	}

	if time.Now().After(getOTPByEmailRow.ExpiresAt) {
		return s.grpc.AsWarn().WithLoggerMessage("Nhập OTP đã hết hạn").Unauthenticated("OTP đã hết hạn")
	}

	deleteOTPByEmailParams := dto.DeleteOtpByEmailAndTypeParams{
		Email: input.Email,
		Type:  enum.OtpTypeSIGN_UP,
	}
	s.authRepository.DeleteOtpByEmailAndType(ctx, &deleteOTPByEmailParams)

	passwordHash, err := s.hasher.HashPassword(input.Password)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi băm mật khẩu").WithErr(err).Internal()
	}

	err = s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
		userRepository := userV1.NewRepository(q)
		authRepository := NewRepository(q)

		createUserParams := userDtoV1.CreateUserParams{
			Email:  input.Email,
			Name:   &input.Name,
			RoleId: uuid.MustParse("019d7bb6-c149-7787-b4a2-c6729961de34"),
		}
		createUserResult, err := userRepository.CreateUser(ctx, &createUserParams)
		if err != nil {
			return err
		}

		createAuthParams := dto.CreateAuthParams{
			UserId:       createUserResult.UserId,
			PasswordHash: &passwordHash,
			Provider:     enum.AuthProviderLOCAL,
		}
		_, err = authRepository.CreateAuth(ctx, &createAuthParams)
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi tạo user").WithErr(err).Internal()
	}
	return nil
}

func (s *service) SendSignUpOtp(ctx context.Context, input *dto.SendSignUpOtpInput, md metadata.RequestMetadata) error {
	checkUserExistsByEmailParams := userDtoV1.CheckUserExistsByEmailParams{
		Email: input.Email,
	}
	exists, err := s.userRepository.CheckUserExistsByEmail(ctx, &checkUserExistsByEmailParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi kiểm tra tồn tại user").WithErr(err).Internal()
	}
	if exists {
		return s.grpc.Unauthenticated("Email đã được sử dụng")
	}

	otp, err := otp.Generate6DigitOTP()
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi tạo OTP").WithErr(err).Internal()
	}
	otpHash, err := s.hasher.HashPassword(otp)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi băm OTP").WithErr(err).Internal()
	}

	createOtpParams := dto.CreateOtpParams{
		Email:     input.Email,
		Otp:       otpHash,
		Type:      enum.OtpTypeSIGN_UP,
		ExpiresAt: time.Now().Add(s.env.OtpExpire),
	}
	err = s.authRepository.CreateOtp(ctx, &createOtpParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi chèn OTP").WithErr(err).Internal()
	}

	event := nats.OtpSignUpEvent{
		To:         input.Email,
		Otp:        otp,
		TTLSeconds: int64(s.env.OtpExpire.Seconds()),
	}
	_, err = s.publisher.PublishOtpSignUpEvent(ctx, event)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi gửi sự kiện OTP").WithErr(err).Internal()
	}
	return nil
}

func (s *service) SignOut(ctx context.Context, input *dto.SignOutInput, md metadata.RequestMetadata) error {
	if s.cache != nil {
		_ = s.cache.Delete(ctx, input.RefreshTokenId)
	}

	deleteRefreshTokenByIdParams := dto.DeleteRefreshTokenByIdParams{
		RefreshTokenId: input.RefreshTokenId,
	}
	_, err := s.authRepository.DeleteRefreshTokenById(ctx, &deleteRefreshTokenByIdParams)
	if err != nil {
		if !errors.Is(err, ErrRefreshTokenNotFound) {
			return s.grpc.WithLoggerMessage("Lỗi khi xóa refresh token").WithErr(err).Internal()
		}
	}
	return nil
}

func (s *service) RefreshToken(ctx context.Context, input *dto.RefreshTokenInput, md metadata.RequestMetadata) (*dto.RefreshTokenResponse, error) {
	if s.cache != nil {
		_ = s.cache.Delete(ctx, input.RefreshTokenId)
	}

	deleteRefreshTokenByIdParams := dto.DeleteRefreshTokenByIdParams{
		RefreshTokenId: input.RefreshTokenId,
	}
	deleteRefreshTokenByIdRow, err := s.authRepository.DeleteRefreshTokenById(ctx, &deleteRefreshTokenByIdParams)
	if err != nil {
		if !errors.Is(err, ErrRefreshTokenNotFound) {
			return nil, s.grpc.WithLoggerMessage("Lỗi khi xóa refresh token").WithErr(err).Internal()
		}
		return nil, s.grpc.Unauthenticated("Refresh token không tồn tại")
	}

	accessTokenParams := token.AccessTokenParams{
		UserId: deleteRefreshTokenByIdRow.UserId,
		AuthId: deleteRefreshTokenByIdRow.AuthId,
		RoleId: deleteRefreshTokenByIdRow.RoleId,
	}
	accessToken, claims, err := s.token.GenerateAccessToken(accessTokenParams)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo access token").WithErr(err).Internal()
	}

	createRefreshToken := dto.CreateRefreshTokenParams{
		AuthId:    deleteRefreshTokenByIdRow.AuthId,
		ExpiresAt: time.Now().Add(s.env.RefreshTokenExpire),
	}
	createRefreshTokenResult, err := s.authRepository.CreateRefreshToken(ctx, &createRefreshToken)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo refresh token").WithErr(err).Internal()
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, createRefreshTokenResult.RefreshTokenId, &cache.RefreshTokenData{
			AuthId: deleteRefreshTokenByIdRow.AuthId,
			UserId: deleteRefreshTokenByIdRow.UserId,
			RoleId: deleteRefreshTokenByIdRow.RoleId,
		}, s.env.RefreshTokenExpire)
	}

	res := dto.RefreshTokenResponse{
		AccessToken:           accessToken,
		RefreshToken:          createRefreshTokenResult.RefreshTokenId.String(),
		AccessTokenExpiresAt:  claims.ExpiresAt,
		RefreshTokenExpiresAt: createRefreshTokenResult.ExpiresAt,
	}
	return &res, nil
}

func (s *service) ChangePassword(ctx context.Context, input *dto.ChangePasswordInput, md metadata.RequestMetadata) error {
	getPasswordHashByUserIdParams := dto.GetPasswordHashByUserIdParams{
		UserId: md.UserId,
	}
	authRow, err := s.authRepository.GetPasswordHashByUserId(ctx, &getPasswordHashByUserIdParams)
	if err != nil {
		if !errors.Is(err, ErrAuthNotFound) {
			return s.grpc.WithLoggerMessage("Lỗi khi truy vấn auth").WithErr(err).Internal()
		}
		return s.grpc.NotFound("Không tìm thấy thông tin xác thực")
	}
	if authRow.PasswordHash == nil {
		return s.grpc.InvalidArgument("Tài khoản đăng nhập bằng phương thức bên thứ 3, không thể đổi mật khẩu")
	}

	ok, err := s.hasher.ComparePassword(input.CurrentPassword, *authRow.PasswordHash)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi so sánh mật khẩu").WithErr(err).Internal()
	}
	if !ok {
		return s.grpc.Unauthenticated("Mật khẩu hiện tại không đúng")
	}

	newHash, err := s.hasher.HashPassword(input.NewPassword)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi băm mật khẩu mới").WithErr(err).Internal()
	}

	updatePasswordHashParams := dto.UpdatePasswordHashParams{
		AuthId:       authRow.AuthId,
		PasswordHash: &newHash,
	}
	err = s.authRepository.UpdatePasswordHash(ctx, &updatePasswordHashParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi cập nhật mật khẩu mới").WithErr(err).Internal()
	}

	return nil
}
