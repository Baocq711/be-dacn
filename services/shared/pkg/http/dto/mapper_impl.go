package dto

import (
	"time"

	v1 "github.com/Baocq711/be-dacn/shared/pb/common/v1"
	converter "github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

func ToPaginationRequest(source *PaginationRequest) *v1.PaginationRequest {
	var pCommonv1PaginationRequest *v1.PaginationRequest
	if source != nil {
		var commonv1PaginationRequest v1.PaginationRequest
		if (*source).Page != nil {
			xint64 := *(*source).Page
			commonv1PaginationRequest.Page = &xint64
		}
		if (*source).Limit != nil {
			xint642 := *(*source).Limit
			commonv1PaginationRequest.Limit = &xint642
		}
		if (*source).Order != nil {
			commonv1Order := dtoOrderToCommonv1Order(*(*source).Order)
			commonv1PaginationRequest.Order = &commonv1Order
		}
		if (*source).Search != nil {
			xstring := *(*source).Search
			commonv1PaginationRequest.Search = &xstring
		}
		commonv1PaginationRequest.CreatedFrom = pTimeTimeToPTimestamppbTimestamp((*source).CreatedFrom)
		commonv1PaginationRequest.CreatedTo = pTimeTimeToPTimestamppbTimestamp((*source).CreatedTo)
		pCommonv1PaginationRequest = &commonv1PaginationRequest
	}
	return pCommonv1PaginationRequest
}
func ToPaginationResponse(source *v1.PaginationResponse) *PaginationResponse {
	var pDtoPaginationResponse *PaginationResponse
	if source != nil {
		var dtoPaginationResponse PaginationResponse
		dtoPaginationResponse.CurrentPage = (*source).CurrentPage
		dtoPaginationResponse.PageSize = (*source).PageSize
		dtoPaginationResponse.TotalItems = (*source).TotalItems
		dtoPaginationResponse.TotalPages = (*source).TotalPages
		pDtoPaginationResponse = &dtoPaginationResponse
	}
	return pDtoPaginationResponse
}
func dtoOrderToCommonv1Order(source Order) v1.Order {
	var commonv1Order v1.Order
	switch source {
	case Order_ASC:
		commonv1Order = v1.Order_ORDER_ASC
	case Order_DESC:
		commonv1Order = v1.Order_ORDER_DESC
	default: // ignored
	}
	return commonv1Order
}
func pTimeTimeToPTimestamppbTimestamp(source *time.Time) *timestamppb.Timestamp {
	var pTimestamppbTimestamp *timestamppb.Timestamp
	if source != nil {
		timestamppbTimestamp := converter.TimeToTimestamp((*source))
		pTimestamppbTimestamp = &timestamppbTimestamp
	}
	return pTimestamppbTimestamp
}
