package v1

import (
	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/http/dto"
)

func PointTransactionTypeProtoToString(value authv1.PointTransactionType) string {
	switch value {
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EARN:
		return "earn"
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_REDEEM:
		return "redeem"
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_EXPIRE:
		return "expire"
	case authv1.PointTransactionType_POINT_TRANSACTION_TYPE_ADJUST:
		return "adjust"
	default:
		return "unspecified"
	}
}

// PointHistoryPaginationResponse gom các trường pagination phẳng trong
// proto GetPointHistoryResponse vào dto.PaginationResponse chung của HTTP.
func PointHistoryPaginationResponse(resp *authv1.GetPointHistoryResponse) *dto.PaginationResponse {
	if resp == nil {
		return nil
	}
	return &dto.PaginationResponse{
		CurrentPage: resp.CurrentPage,
		PageSize:    resp.PageSize,
		TotalItems:  resp.TotalItems,
		TotalPages:  resp.TotalPages,
	}
}
