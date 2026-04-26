package dto

import (
	"github.com/Baocq711/be-dacn/auth-service/internal/domains/loyalty/v1/enum"
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/google/uuid"
)

func ProtoToEnumPointTransactionType(t authv1.PointTransactionType) enum.PointTransactionType {
	switch t {
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EARN:
		return enum.PointTransactionType_EARN
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_REDEEM:
		return enum.PointTransactionType_REDEEM
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EXPIRE:
		return enum.PointTransactionType_EXPIRE
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_ADJUST:
		return enum.PointTransactionType_ADJUST
	default:
		return enum.PointTransactionType_UNSPECIFIED
	}
}

func EnumToProtoPointTransactionType(t enum.PointTransactionType) authv1.PointTransactionType {
	switch t {
	case enum.PointTransactionType_EARN:
		return authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EARN
	case enum.PointTransactionType_REDEEM:
		return authv1.PointTransactionType_POINT_TRANSACTION_TYPE_REDEEM
	case enum.PointTransactionType_EXPIRE:
		return authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EXPIRE
	case enum.PointTransactionType_ADJUST:
		return authv1.PointTransactionType_POINT_TRANSACTION_TYPE_ADJUST
	default:
		return authv1.PointTransactionType_POINT_TRANSACTION_TYPE_UNSPECIFIED
	}
}

func StringPtrToUUIDPtr(s *string) *uuid.UUID {
	if s == nil {
		return nil
	}
	id := uuid.MustParse(*s)
	return &id
}

func UUIDPtrToStringPtr(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}
