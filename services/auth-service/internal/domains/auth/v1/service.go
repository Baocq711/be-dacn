package v1

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/auth-service/config"
	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/clients/google"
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
	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/Baocq711/be-dacn/shared/pkg/token"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/hasher"
	"github.com/Baocq711/be-dacn/shared/pkg/utils/otp"
)

type UserRepository interface {
	CheckUserExistsByEmail(context.Context, *userDtoV1.CheckUserExistsByEmailParams) (bool, error)
}

type ServiceDeps struct {
	UserRepository UserRepository
	Repository     Repository
	Cache          *cache.RefreshTokenCache
	GoogleClient   *google.Client
	GoogleState    *GoogleStateStore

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
	SendForgotPasswordOtp(context.Context, *dto.SendForgotPasswordOtpInput, metadata.RequestMetadata) error
	ResetPassword(context.Context, *dto.ResetPasswordInput, metadata.RequestMetadata) error
	SignOut(context.Context, *dto.SignOutInput, metadata.RequestMetadata) error
	RefreshToken(context.Context, *dto.RefreshTokenInput, metadata.RequestMetadata) (*dto.RefreshTokenResponse, error)
	ChangePassword(context.Context, *dto.ChangePasswordInput, metadata.RequestMetadata) error
	GetGoogleAuthUrl(context.Context, *dto.GetGoogleAuthUrlInput, metadata.RequestMetadata) (*dto.GetGoogleAuthUrlResponse, error)
	GoogleCallback(context.Context, *dto.GoogleCallbackInput, metadata.RequestMetadata) (*dto.GoogleCallbackResponse, error)
}

type service struct {
	userRepository UserRepository
	repository     Repository
	cache          *cache.RefreshTokenCache
	googleClient   *google.Client
	googleState    *GoogleStateStore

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
		repository:     deps.Repository,
		cache:          deps.Cache,
		googleClient:   deps.GoogleClient,
		googleState:    deps.GoogleState,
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
	user, err := s.repository.GetAuthByEmail(ctx, &findAuthByEmailParams)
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
	createRefreshTokenResult, err := s.repository.CreateRefreshToken(ctx, &createRefreshToken)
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
	getOTPByEmailRow, err := s.repository.GetOtpByEmailAndType(ctx, &getOTPByEmailParams)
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
		s.repository.UpdateFailedAttemptsOtpById(ctx, &updateFailedAttemptsOTPById)
		return s.grpc.AsWarn().WithLoggerMessage("Nhập sai OTP").Unauthenticated("OTP không đúng")
	}

	if time.Now().After(getOTPByEmailRow.ExpiresAt) {
		return s.grpc.AsWarn().WithLoggerMessage("Nhập OTP đã hết hạn").Unauthenticated("OTP đã hết hạn")
	}

	deleteOTPByEmailParams := dto.DeleteOtpByEmailAndTypeParams{
		Email: input.Email,
		Type:  enum.OtpTypeSIGN_UP,
	}
	s.repository.DeleteOtpByEmailAndType(ctx, &deleteOTPByEmailParams)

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
			RoleId: seed.RoleUserID,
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
		Email:    input.Email,
		Provider: enum.AuthProviderLOCAL,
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
	err = s.repository.CreateOtp(ctx, &createOtpParams)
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

func (s *service) SendForgotPasswordOtp(ctx context.Context, input *dto.SendForgotPasswordOtpInput, md metadata.RequestMetadata) error {
	checkUserExistsByEmailParams := userDtoV1.CheckUserExistsByEmailParams{
		Email:    input.Email,
		Provider: enum.AuthProviderLOCAL,
	}
	exists, err := s.userRepository.CheckUserExistsByEmail(ctx, &checkUserExistsByEmailParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi kiểm tra tồn tại user").WithErr(err).Internal()
	}
	if !exists {
		return s.grpc.NotFound("Email không tồn tại")
	}

	otpCode, err := otp.Generate6DigitOTP()
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi tạo OTP").WithErr(err).Internal()
	}
	otpHash, err := s.hasher.HashPassword(otpCode)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi băm OTP").WithErr(err).Internal()
	}

	createOtpParams := dto.CreateOtpParams{
		Email:     input.Email,
		Otp:       otpHash,
		Type:      enum.OtpTypeRESET_PASSWORD,
		ExpiresAt: time.Now().Add(s.env.OtpExpire),
	}
	err = s.repository.CreateOtp(ctx, &createOtpParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi chèn OTP").WithErr(err).Internal()
	}

	event := nats.OtpEvent{
		To:         input.Email,
		Otp:        otpCode,
		TTLSeconds: int64(s.env.OtpExpire.Seconds()),
	}
	_, err = s.publisher.PublishOtpResetPasswordEvent(ctx, event)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi gửi sự kiện OTP reset password").WithErr(err).Internal()
	}
	return nil
}

func (s *service) ResetPassword(ctx context.Context, input *dto.ResetPasswordInput, md metadata.RequestMetadata) error {
	getOTPByEmailParams := dto.GetOtpByEmailAndTypeParams{
		Email: input.Email,
		Type:  enum.OtpTypeRESET_PASSWORD,
	}
	getOTPByEmailRow, err := s.repository.GetOtpByEmailAndType(ctx, &getOTPByEmailParams)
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
		s.repository.UpdateFailedAttemptsOtpById(ctx, &updateFailedAttemptsOTPById)
		return s.grpc.AsWarn().WithLoggerMessage("Nhập sai OTP").Unauthenticated("OTP không đúng")
	}

	if time.Now().After(getOTPByEmailRow.ExpiresAt) {
		return s.grpc.AsWarn().WithLoggerMessage("Nhập OTP đã hết hạn").Unauthenticated("OTP đã hết hạn")
	}

	getAuthByEmailParams := dto.GetAuthByEmailParams{
		Email:    input.Email,
		Provider: enum.AuthProviderLOCAL,
	}
	authRow, err := s.repository.GetAuthByEmail(ctx, &getAuthByEmailParams)
	if err != nil {
		if !errors.Is(err, ErrAuthNotFound) {
			return s.grpc.WithLoggerMessage("Lỗi khi truy vấn auth").WithErr(err).Internal()
		}
		return s.grpc.NotFound("Email không tồn tại")
	}

	newHash, err := s.hasher.HashPassword(input.NewPassword)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi băm mật khẩu mới").WithErr(err).Internal()
	}

	updatePasswordHashParams := dto.UpdatePasswordHashParams{
		AuthId:       authRow.AuthId,
		PasswordHash: &newHash,
	}
	err = s.repository.UpdatePasswordHash(ctx, &updatePasswordHashParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi cập nhật mật khẩu mới").WithErr(err).Internal()
	}

	deleteOTPByEmailParams := dto.DeleteOtpByEmailAndTypeParams{
		Email: input.Email,
		Type:  enum.OtpTypeRESET_PASSWORD,
	}
	s.repository.DeleteOtpByEmailAndType(ctx, &deleteOTPByEmailParams)

	return nil
}

func (s *service) SignOut(ctx context.Context, input *dto.SignOutInput, md metadata.RequestMetadata) error {
	if s.cache != nil {
		_ = s.cache.Delete(ctx, input.RefreshTokenId)
	}

	deleteRefreshTokenByIdParams := dto.DeleteRefreshTokenByIdParams{
		RefreshTokenId: input.RefreshTokenId,
	}
	_, err := s.repository.DeleteRefreshTokenById(ctx, &deleteRefreshTokenByIdParams)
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
	deleteRefreshTokenByIdRow, err := s.repository.DeleteRefreshTokenById(ctx, &deleteRefreshTokenByIdParams)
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
	createRefreshTokenResult, err := s.repository.CreateRefreshToken(ctx, &createRefreshToken)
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
	authRow, err := s.repository.GetPasswordHashByUserId(ctx, &getPasswordHashByUserIdParams)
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
	err = s.repository.UpdatePasswordHash(ctx, &updatePasswordHashParams)
	if err != nil {
		return s.grpc.WithLoggerMessage("Lỗi khi cập nhật mật khẩu mới").WithErr(err).Internal()
	}

	return nil
}

func (s *service) GetGoogleAuthUrl(ctx context.Context, input *dto.GetGoogleAuthUrlInput, md metadata.RequestMetadata) (*dto.GetGoogleAuthUrlResponse, error) {
	if s.googleClient == nil || s.googleState == nil {
		return nil, s.grpc.WithLoggerMessage("Google OAuth chưa được cấu hình").Internal()
	}

	state, err := s.googleState.Generate(ctx, GoogleStateData{
		RedirectURI: strings.TrimSpace(input.RedirectUri),
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo state OAuth").WithErr(err).Internal()
	}

	return &dto.GetGoogleAuthUrlResponse{
		AuthUrl: s.googleClient.AuthCodeUrl(state),
		State:   state,
	}, nil
}

func (s *service) GoogleCallback(ctx context.Context, input *dto.GoogleCallbackInput, md metadata.RequestMetadata) (*dto.GoogleCallbackResponse, error) {
	if s.googleClient == nil || s.googleState == nil {
		return nil, s.grpc.WithLoggerMessage("Google OAuth chưa được cấu hình").Internal()
	}

	stateData, err := s.googleState.Consume(ctx, input.State)
	if err != nil {
		if errors.Is(err, ErrInvalidOAuthState) {
			return nil, s.grpc.AsWarn().WithLoggerMessage("State OAuth không hợp lệ").Unauthenticated("State không hợp lệ hoặc đã hết hạn")
		}
		return nil, s.grpc.WithLoggerMessage("Lỗi khi đọc state OAuth").WithErr(err).Internal()
	}

	oauthToken, err := s.googleClient.Exchange(ctx, input.Code)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi đổi authorization code").WithErr(err).Unauthenticated("Đăng nhập Google thất bại")
	}

	info, err := s.googleClient.FetchUserInfo(ctx, oauthToken)
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi lấy thông tin Google user").WithErr(err).Internal()
	}
	if !info.EmailVerified {
		return nil, s.grpc.AsWarn().WithLoggerMessage("Email Google chưa được xác thực").Unauthenticated("Email Google chưa được xác thực")
	}

	providerId := info.Sub
	email := strings.ToLower(strings.TrimSpace(info.Email))
	var refreshToken *string
	if oauthToken.RefreshToken != "" {
		rt := oauthToken.RefreshToken
		refreshToken = &rt
	}

	var (
		authId uuid.UUID
		userId uuid.UUID
		roleId uuid.UUID
	)

	authRow, err := s.repository.GetAuthByProviderId(ctx, &dto.GetAuthByProviderIdParams{
		Provider:   enum.AuthProviderGOOGLE,
		ProviderId: &providerId,
	})
	switch {
	case err == nil:
		authId = authRow.AuthId
		userId = authRow.UserId
		roleId = authRow.RoleId
		if refreshToken != nil {
			_ = s.repository.UpdateProviderRefreshTokenById(ctx, &dto.UpdateProviderRefreshTokenByIdParams{
				AuthId:               authId,
				ProviderRefreshToken: refreshToken,
			})
		}
	case errors.Is(err, ErrAuthNotFound):
		userRow, errLookup := s.repository.GetUserIdByEmail(ctx, &dto.GetUserIdByEmailParams{Email: email})
		if errLookup != nil && !errors.Is(errLookup, ErrUserNotFound) {
			return nil, s.grpc.WithLoggerMessage("Lỗi khi tra cứu user theo email").WithErr(errLookup).Internal()
		}

		if errLookup == nil {
			userId = userRow.UserId
			roleId = userRow.RoleId
			created, errCreate := s.repository.CreateAuthForExistingUser(ctx, &dto.CreateAuthForExistingUserParams{
				UserId:               userId,
				Provider:             enum.AuthProviderGOOGLE,
				ProviderId:           &providerId,
				ProviderRefreshToken: refreshToken,
			})
			if errCreate != nil {
				if errors.Is(errCreate, ErrAuthAlreadyExists) {
					return nil, s.grpc.AsWarn().WithLoggerMessage("Tài khoản Google đã được liên kết").Unauthenticated("Tài khoản đã được liên kết")
				}
				return nil, s.grpc.WithLoggerMessage("Lỗi khi liên kết Google").WithErr(errCreate).Internal()
			}
			authId = created.AuthId
		} else {
			defaultRoleId, errParse := uuid.Parse(s.env.GoogleOAuthDefaultRole)
			if errParse != nil {
				return nil, s.grpc.WithLoggerMessage("Cấu hình GOOGLE_OAUTH_DEFAULT_ROLE_ID không hợp lệ").WithErr(errParse).Internal()
			}
			name := strings.TrimSpace(info.Name)
			namePtr := &name
			if name == "" {
				namePtr = nil
			}
			errTx := s.tx.ExecTx(ctx, func(q *sqlc.Queries) error {
				userRepository := userV1.NewRepository(q)
				authRepository := NewRepository(q)
				userResult, errCreate := userRepository.CreateUser(ctx, &userDtoV1.CreateUserParams{
					Email:  email,
					Name:   namePtr,
					RoleId: defaultRoleId,
				})
				if errCreate != nil {
					return errCreate
				}
				userId = userResult.UserId
				roleId = defaultRoleId
				created, errCreateAuth := authRepository.CreateAuthForExistingUser(ctx, &dto.CreateAuthForExistingUserParams{
					UserId:               userId,
					Provider:             enum.AuthProviderGOOGLE,
					ProviderId:           &providerId,
					ProviderRefreshToken: refreshToken,
				})
				if errCreateAuth != nil {
					return errCreateAuth
				}
				authId = created.AuthId
				return nil
			})
			if errTx != nil {
				return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo user từ Google").WithErr(errTx).Internal()
			}
		}
	default:
		return nil, s.grpc.WithLoggerMessage("Lỗi khi truy vấn auth theo provider id").WithErr(err).Internal()
	}

	accessToken, claims, err := s.token.GenerateAccessToken(token.AccessTokenParams{
		UserId: userId,
		AuthId: authId,
		RoleId: roleId,
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo access token").WithErr(err).Internal()
	}

	createRefreshTokenResult, err := s.repository.CreateRefreshToken(ctx, &dto.CreateRefreshTokenParams{
		AuthId:    authId,
		ExpiresAt: time.Now().Add(s.env.RefreshTokenExpire),
	})
	if err != nil {
		return nil, s.grpc.WithLoggerMessage("Lỗi khi tạo refresh token").WithErr(err).Internal()
	}

	if s.cache != nil {
		_ = s.cache.Set(ctx, createRefreshTokenResult.RefreshTokenId, &cache.RefreshTokenData{
			AuthId: authId,
			UserId: userId,
			RoleId: roleId,
		}, s.env.RefreshTokenExpire)
	}

	return &dto.GoogleCallbackResponse{
		AccessToken:           accessToken,
		RefreshToken:          createRefreshTokenResult.RefreshTokenId.String(),
		AccessTokenExpiresAt:  claims.ExpiresAt,
		RefreshTokenExpiresAt: createRefreshTokenResult.ExpiresAt,
		RedirectUri:           stateData.RedirectURI,
	}, nil
}
