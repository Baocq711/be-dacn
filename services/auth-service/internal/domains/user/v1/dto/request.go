package dto

import (
	"time"

	"github.com/Baocq711/be-dacn/auth-service/internal/domains/user/v1/enum"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
)

type UpdateMeRequest struct {
	Name        *string      `field:"name" validate:"omitempty" mod:"trim"`
	Phone       *string      `field:"phone" validate:"omitempty,e164" mod:"trim"`
	DateOfBirth *time.Time   `field:"dateOfBirth" validate:"omitempty"`
	Gender      *enum.Gender `field:"gender" validate:"omitempty,oneof=0 1 2" mod:"trim"`
}

type UploadAvatarRequest struct {
	Avatar   []byte `field:"avatar" validate:"required"`
	FileName string `field:"fileName" validate:"required" mod:"trim"`
}

type ListUsersRequest struct {
	Pagination *dto.PaginationRequest
	Search     *string `field:"search" validate:"omitempty" mod:"trim"`
	RoleId     *string `field:"roleId" validate:"omitempty,uuid" mod:"trim"`
}

type GetUserByIdRequest struct {
	UserId string `field:"userId" validate:"required,uuid" mod:"trim"`
}

type UpdateUserByIdRequest struct {
	UserId        string       `field:"userId" validate:"required,uuid" mod:"trim"`
	Name          *string      `field:"name" validate:"omitempty" mod:"trim"`
	Phone         *string      `field:"phone" validate:"omitempty,e164" mod:"trim"`
	DateOfBirth   *time.Time   `field:"dateOfBirth" validate:"omitempty"`
	Gender        *enum.Gender `field:"gender" validate:"omitempty,oneof=0 1 2"`
	EmailVerified *bool        `field:"emailVerified" validate:"omitempty"`
	PhoneVerified *bool        `field:"phoneVerified" validate:"omitempty"`
}

type DeleteUserByIdRequest struct {
	UserId string `field:"userId" validate:"required,uuid" mod:"trim"`
}

type CreateUserByAdminRequest struct {
	Email         string       `field:"email" validate:"required,email" mod:"trim"`
	Password      string       `field:"password" validate:"required,min=8"`
	RoleId        string       `field:"roleId" validate:"required,uuid" mod:"trim"`
	Name          *string      `field:"name" validate:"omitempty" mod:"trim"`
	Phone         *string      `field:"phone" validate:"omitempty,e164" mod:"trim"`
	DateOfBirth   *time.Time   `field:"dateOfBirth" validate:"omitempty"`
	Gender        *enum.Gender `field:"gender" validate:"omitempty,oneof=0 1 2"`
	EmailVerified *bool        `field:"emailVerified" validate:"omitempty"`
	PhoneVerified *bool        `field:"phoneVerified" validate:"omitempty"`
}
