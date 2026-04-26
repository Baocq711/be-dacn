package dto

import (
	v1 "github.com/Baocq711/be-dacn/shared/pb/common/v1"
	converter "github.com/Baocq711/be-dacn/shared/pkg/utils/converter"
)

func ToPaginationRequest(source *v1.PaginationRequest) *PaginationRequest {
	var pDtoPaginationRequest *PaginationRequest
	if source != nil {
		var dtoPaginationRequest PaginationRequest
		if (*source).Page != nil {
			xint64 := *(*source).Page
			dtoPaginationRequest.Page = &xint64
		}
		if (*source).Limit != nil {
			xint642 := *(*source).Limit
			dtoPaginationRequest.Limit = &xint642
		}
		if (*source).Order != nil {
			dtoOrder := commonv1OrderToDtoOrder(*(*source).Order)
			dtoPaginationRequest.Order = &dtoOrder
		}
		if (*source).Search != nil {
			xstring := *(*source).Search
			dtoPaginationRequest.Search = &xstring
		}
		dtoPaginationRequest.CreatedFrom = converter.TimestampToTimePtr((*source).CreatedFrom)
		dtoPaginationRequest.CreatedTo = converter.TimestampToTimePtr((*source).CreatedTo)
		pDtoPaginationRequest = &dtoPaginationRequest
	}
	return pDtoPaginationRequest
}
func ToPaginationResponse(source *PaginationResponse) *v1.PaginationResponse {
	var pCommonv1PaginationResponse *v1.PaginationResponse
	if source != nil {
		var commonv1PaginationResponse v1.PaginationResponse
		commonv1PaginationResponse.CurrentPage = (*source).CurrentPage
		commonv1PaginationResponse.PageSize = (*source).PageSize
		commonv1PaginationResponse.TotalItems = (*source).TotalItems
		commonv1PaginationResponse.TotalPages = (*source).TotalPages
		pCommonv1PaginationResponse = &commonv1PaginationResponse
	}
	return pCommonv1PaginationResponse
}
func commonv1OrderToDtoOrder(source v1.Order) Order {
	var dtoOrder Order
	switch source {
	case v1.Order_ORDER_ASC:
		dtoOrder = Order_ASC
	case v1.Order_ORDER_DESC:
		dtoOrder = Order_DESC
	default: // ignored
	}
	return dtoOrder
}
