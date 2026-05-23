package v1

import (
	"context"

	"github.com/Baocq711/be-dacn/auth-service/generated/sqlc"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/dto"
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/auth/v1/enum"
	"github.com/google/uuid"
)

// AdminCreateAuthAdapter cho phép user/v1.Service tạo bản ghi auth (provider local)
// trong cùng transaction với việc tạo user, mà không tạo ra circular import.
type AdminCreateAuthAdapter struct{}

func NewAdminCreateAuthAdapter() *AdminCreateAuthAdapter {
	return &AdminCreateAuthAdapter{}
}

func (a *AdminCreateAuthAdapter) CreateLocalAuth(ctx context.Context, q sqlc.Querier, userId uuid.UUID, passwordHash string) error {
	repo := NewRepository(q)
	_, err := repo.CreateAuth(ctx, &dto.CreateAuthParams{
		UserId:       userId,
		PasswordHash: &passwordHash,
		Provider:     enum.AuthProviderLOCAL,
	})
	return err
}
