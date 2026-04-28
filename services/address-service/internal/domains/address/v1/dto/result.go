package dto

import (
	"time"

	"github.com/google/uuid"
)

type ProvinceResult struct {
	Code     string
	Name     string
	NameEn   string
	FullName string
	CodeName string
}

type DistrictResult struct {
	Code         string
	ProvinceCode string
	Name         string
	NameEn       string
	FullName     string
	CodeName     string
}

type WardResult struct {
	Code         string
	DistrictCode string
	Name         string
	NameEn       string
	FullName     string
	CodeName     string
}

type GetAddressResult struct {
	AddressId         uuid.UUID
	UserId            uuid.UUID
	Label             *string
	Name              string
	Phone             string
	ProvinceCode      string
	DistrictCode      string
	WardCode          string
	Detail            string
	IsDefaultShipping bool
	IsDefaultBilling  bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreateAddressResult = GetAddressResult
type UpdateAddressResult = GetAddressResult
type ListAddressesByUserIdResult = GetAddressResult
