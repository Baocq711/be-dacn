package v1

import (
	"context"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	orderV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1"
	orderDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/dto"
	returnEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/return/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	sharedDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

type Service interface {
	CreateReturnRequest(context.Context, *dto.CreateReturnRequestInput, metadata.RequestMetadata) (*dto.CreateReturnRequestResponse, error)
	GetReturnRequestById(context.Context, *dto.GetReturnRequestByIdInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
	GetReturnRequestByIdForManagement(context.Context, *dto.GetReturnRequestByIdInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
	ListMyReturnRequests(context.Context, *dto.ListMyReturnRequestsInput, metadata.RequestMetadata) (*dto.ListMyReturnRequestsResponse, error)
	CancelReturnRequest(context.Context, *dto.CancelReturnRequestInput, metadata.RequestMetadata) error

	ListReturnRequestsForAdmin(context.Context, *dto.ListReturnRequestsForAdminInput, metadata.RequestMetadata) (*dto.ListReturnRequestsForAdminResponse, error)
	ApproveReturnRequest(context.Context, *dto.ApproveReturnRequestInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
	RejectReturnRequest(context.Context, *dto.RejectReturnRequestInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
	ConfirmReturnReceived(context.Context, *dto.ConfirmReturnReceivedInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
	ProcessRefund(context.Context, *dto.ProcessRefundInput, metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error)
}

type OrderRepository interface {
	GetOrderById(ctx context.Context, params *orderDtoV1.GetOrderByIdParams) (*orderDtoV1.GetOrderByIdResult, error)
	GetOrderItemsByOrderId(ctx context.Context, params *orderDtoV1.GetOrderItemsByOrderIdParams) ([]*orderDtoV1.GetOrderItemsByOrderIdResult, error)
	UpdateOrderStatusById(ctx context.Context, params *orderDtoV1.UpdateOrderStatusByIdParams) (*orderDtoV1.UpdateOrderStatusByIdResult, error)
}

type ServiceDeps struct {
	Repository       Repository
	RepositoryMapper dto.RepositoryMapper
	OrderRepository  OrderRepository
	OrderMapper      orderDtoV1.RepositoryMapper
	Tx               db.TxManager
	Grpc             *grpc.Error
}

type service struct {
	repository       Repository
	repositoryMapper dto.RepositoryMapper
	orderRepository  OrderRepository
	orderMapper      orderDtoV1.RepositoryMapper
	tx               db.TxManager
	grpc             *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:       deps.Repository,
		repositoryMapper: deps.RepositoryMapper,
		orderRepository:  deps.OrderRepository,
		orderMapper:      deps.OrderMapper,
		tx:               deps.Tx,
		grpc:             deps.Grpc,
	}
}

func (s *service) CreateReturnRequest(ctx context.Context, input *dto.CreateReturnRequestInput, md metadata.RequestMetadata) (*dto.CreateReturnRequestResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn chưa đăng nhập")
	}

	order, err := s.orderRepository.GetOrderById(ctx, &orderDtoV1.GetOrderByIdParams{OrderId: input.OrderId})
	if err != nil {
		if errors.Is(err, orderV1.ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy đơn hàng")
	}
	if order.UserId != md.UserId {
		return nil, s.grpc.PermissionDenied("Đơn hàng không thuộc về bạn")
	}
	if order.Status != orderEnumV1.OrderStatusDELIVERING && order.Status != orderEnumV1.OrderStatusCOMPLETED {
		return nil, s.grpc.FailedPrecondition("Đơn hàng không đủ điều kiện để trả hàng")
	}

	existsActiveReturn, err := s.repository.CheckReturnExistsForOrder(ctx, &dto.CheckReturnExistsForOrderParams{OrderId: input.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi kiểm tra yêu cầu trả hàng đang xử lý")
	}
	if existsActiveReturn {
		return nil, s.grpc.AlreadyExists("Đã có yêu cầu trả hàng đang xử lý cho đơn này")
	}

	orderItems, err := s.orderRepository.GetOrderItemsByOrderId(ctx, &orderDtoV1.GetOrderItemsByOrderIdParams{OrderId: input.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách item của đơn hàng")
	}

	orderItemMap := make(map[uuid.UUID]*orderDtoV1.GetOrderItemsByOrderIdResult, len(orderItems))
	for _, oi := range orderItems {
		orderItemMap[oi.OrderItemId] = oi
	}

	var refundAmount int64
	for _, item := range input.Items {
		orderItem, ok := orderItemMap[item.OrderItemId]
		if !ok {
			return nil, s.grpc.InvalidArgument("Item không thuộc đơn hàng")
		}

		alreadyReturned, err := s.repository.SumReturnedQuantityByOrderItem(ctx, &dto.SumReturnedQuantityByOrderItemParams{OrderItemId: item.OrderItemId})
		if err != nil {
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tính số lượng đã trả")
		}
		if alreadyReturned+item.Quantity > orderItem.Quantity {
			return nil, s.grpc.InvalidArgument("Số lượng trả vượt quá số lượng đã mua")
		}
		refundAmount += orderItem.FinalPrice * item.Quantity
	}

	var returnReq *dto.CreateReturnRequestResult
	var returnItems []*dto.CreateReturnRequestItemResult

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		txRepo := NewRepository(q, s.repositoryMapper)

		createdReturn, err := txRepo.CreateReturnRequest(ctx, &dto.CreateReturnRequestParams{
			OrderId:      input.OrderId,
			UserId:       md.UserId,
			ReasonCode:   input.ReasonCode,
			ReasonText:   input.ReasonText,
			Photos:       input.Photos,
			RefundMethod: input.RefundMethod,
			RefundAmount: refundAmount,
		})
		if err != nil {
			return s.grpc.MapDBToGRPC(err, "Lỗi khi tạo yêu cầu trả hàng")
		}
		returnReq = createdReturn

		for _, item := range input.Items {
			created, err := txRepo.CreateReturnRequestItem(ctx, &dto.CreateReturnRequestItemParams{
				ReturnRequestId: createdReturn.ReturnRequestId,
				OrderItemId:     item.OrderItemId,
				Quantity:        item.Quantity,
				ItemCondition:   item.ItemCondition,
			})
			if err != nil {
				return s.grpc.MapDBToGRPC(err, "Lỗi khi tạo item trả hàng")
			}
			returnItems = append(returnItems, created)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	items, err := s.repository.ListReturnRequestItems(ctx, &dto.ListReturnRequestItemsParams{ReturnRequestId: returnReq.ReturnRequestId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách item của yêu cầu trả hàng")
	}

	return &dto.CreateReturnRequestResponse{
		ReturnRequest: rowToReturnRequest(returnReq),
		Items:         itemRowsToResponse(items),
	}, nil
}

func (s *service) GetReturnRequestById(ctx context.Context, input *dto.GetReturnRequestByIdInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn chưa đăng nhập")
	}
	row, err := s.repository.GetReturnRequestById(ctx, &dto.GetReturnRequestByIdParams{ReturnRequestId: input.ReturnRequestId})
	if err != nil {
		if errors.Is(err, ErrReturnRequestNotFound) {
			return nil, s.grpc.NotFound("Yêu cầu trả hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy yêu cầu trả hàng")
	}
	if row.UserId != md.UserId {
		return nil, s.grpc.PermissionDenied("Yêu cầu trả hàng không thuộc về bạn")
	}

	items, err := s.repository.ListReturnRequestItems(ctx, &dto.ListReturnRequestItemsParams{ReturnRequestId: row.ReturnRequestId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy item của yêu cầu trả hàng")
	}

	return &dto.GetReturnRequestByIdResponse{
		ReturnRequest: rowToReturnRequest(row),
		Items:         itemRowsToResponse(items),
	}, nil
}

func (s *service) GetReturnRequestByIdForManagement(ctx context.Context, input *dto.GetReturnRequestByIdInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	row, err := s.repository.GetReturnRequestById(ctx, &dto.GetReturnRequestByIdParams{ReturnRequestId: input.ReturnRequestId})
	if err != nil {
		if errors.Is(err, ErrReturnRequestNotFound) {
			return nil, s.grpc.NotFound("Yêu cầu trả hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy yêu cầu trả hàng")
	}
	items, err := s.repository.ListReturnRequestItems(ctx, &dto.ListReturnRequestItemsParams{ReturnRequestId: row.ReturnRequestId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy item của yêu cầu trả hàng")
	}
	return &dto.GetReturnRequestByIdResponse{
		ReturnRequest: rowToReturnRequest(row),
		Items:         itemRowsToResponse(items),
	}, nil
}

func (s *service) ListMyReturnRequests(ctx context.Context, input *dto.ListMyReturnRequestsInput, md metadata.RequestMetadata) (*dto.ListMyReturnRequestsResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn chưa đăng nhập")
	}
	page, limit, offset := normalizePagination(input.PaginationRequest)

	type listResult struct {
		rows []*dto.ListReturnRequestsByUserResult
		err  error
	}
	type countResult struct {
		count int64
		err   error
	}

	listCh := make(chan listResult, 1)
	countCh := make(chan countResult, 1)

	go func() {
		rows, err := s.repository.ListReturnRequestsByUser(ctx, &dto.ListReturnRequestsByUserParams{
			UserId: md.UserId,
			Status: input.Status,
			Offset: offset,
			Limit:  limit,
		})
		listCh <- listResult{rows: rows, err: err}
	}()

	go func() {
		count, err := s.repository.CountReturnRequestsByUser(ctx, &dto.CountReturnRequestsByUserParams{
			UserId: md.UserId,
			Status: input.Status,
		})
		countCh <- countResult{count: count, err: err}
	}()

	lr := <-listCh
	cr := <-countCh

	if lr.err != nil {
		return nil, s.grpc.MapDBToGRPC(lr.err, "Lỗi khi lấy danh sách yêu cầu trả hàng")
	}
	if cr.err != nil {
		return nil, s.grpc.MapDBToGRPC(cr.err, "Lỗi khi đếm yêu cầu trả hàng")
	}

	requests := make([]*dto.ReturnRequest, len(lr.rows))
	for i, r := range lr.rows {
		requests[i] = rowToReturnRequest(r)
	}

	totalPages := (cr.count + limit - 1) / limit
	return &dto.ListMyReturnRequestsResponse{
		ReturnRequests: requests,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cr.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) ListReturnRequestsForAdmin(ctx context.Context, input *dto.ListReturnRequestsForAdminInput, md metadata.RequestMetadata) (*dto.ListReturnRequestsForAdminResponse, error) {
	page, limit, offset := normalizePagination(input.PaginationRequest)

	type listResult struct {
		rows []*dto.ListReturnRequestsForAdminResult
		err  error
	}
	type countResult struct {
		count int64
		err   error
	}

	listCh := make(chan listResult, 1)
	countCh := make(chan countResult, 1)

	go func() {
		rows, err := s.repository.ListReturnRequestsForAdmin(ctx, &dto.ListReturnRequestsForAdminParams{
			Status: input.Status,
			Offset: offset,
			Limit:  limit,
		})
		listCh <- listResult{rows: rows, err: err}
	}()
	go func() {
		count, err := s.repository.CountReturnRequestsForAdmin(ctx, &dto.CountReturnRequestsForAdminParams{Status: input.Status})
		countCh <- countResult{count: count, err: err}
	}()

	lr := <-listCh
	cr := <-countCh

	if lr.err != nil {
		return nil, s.grpc.MapDBToGRPC(lr.err, "Lỗi khi lấy danh sách yêu cầu trả hàng")
	}
	if cr.err != nil {
		return nil, s.grpc.MapDBToGRPC(cr.err, "Lỗi khi đếm yêu cầu trả hàng")
	}

	requests := make([]*dto.ReturnRequest, len(lr.rows))
	for i, r := range lr.rows {
		requests[i] = rowToReturnRequest(r)
	}

	totalPages := (cr.count + limit - 1) / limit
	return &dto.ListReturnRequestsForAdminResponse{
		ReturnRequests: requests,
		PaginationResponse: &sharedDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  cr.count,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) ApproveReturnRequest(ctx context.Context, input *dto.ApproveReturnRequestInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	return s.transitionStatus(ctx, input.ReturnRequestId, returnEnumV1.ReturnStatusPENDING_APPROVAL, returnEnumV1.ReturnStatusAPPROVED, input.AdminNote)
}

func (s *service) RejectReturnRequest(ctx context.Context, input *dto.RejectReturnRequestInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	return s.transitionStatus(ctx, input.ReturnRequestId, returnEnumV1.ReturnStatusPENDING_APPROVAL, returnEnumV1.ReturnStatusREJECTED, input.AdminNote)
}

func (s *service) ConfirmReturnReceived(ctx context.Context, input *dto.ConfirmReturnReceivedInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	resp, err := s.transitionStatus(ctx, input.ReturnRequestId, returnEnumV1.ReturnStatusAPPROVED, returnEnumV1.ReturnStatusRECEIVED, input.AdminNote)
	if err != nil {
		return nil, err
	}

	_, _ = s.transitionOrderStatus(ctx, resp.ReturnRequest.OrderId, orderEnumV1.OrderStatusRETURNED)
	return resp, nil
}

func (s *service) ProcessRefund(ctx context.Context, input *dto.ProcessRefundInput, md metadata.RequestMetadata) (*dto.GetReturnRequestByIdResponse, error) {
	resp, err := s.transitionStatus(ctx, input.ReturnRequestId, returnEnumV1.ReturnStatusRECEIVED, returnEnumV1.ReturnStatusREFUNDED, input.AdminNote)
	if err != nil {
		return nil, err
	}

	_, _ = s.transitionOrderStatus(ctx, resp.ReturnRequest.OrderId, orderEnumV1.OrderStatusREFUNDED)
	return resp, nil
}

func (s *service) CancelReturnRequest(ctx context.Context, input *dto.CancelReturnRequestInput, md metadata.RequestMetadata) error {
	if md.UserId == uuid.Nil {
		return s.grpc.Unauthenticated("Bạn chưa đăng nhập")
	}
	row, err := s.repository.GetReturnRequestById(ctx, &dto.GetReturnRequestByIdParams{ReturnRequestId: input.ReturnRequestId})
	if err != nil {
		if errors.Is(err, ErrReturnRequestNotFound) {
			return s.grpc.NotFound("Yêu cầu trả hàng không tồn tại")
		}
		return s.grpc.MapDBToGRPC(err, "Lỗi khi lấy yêu cầu trả hàng")
	}
	if row.UserId != md.UserId {
		return s.grpc.PermissionDenied("Yêu cầu trả hàng không thuộc về bạn")
	}
	if row.Status != returnEnumV1.ReturnStatusPENDING_APPROVAL {
		return s.grpc.FailedPrecondition("Chỉ có thể huỷ yêu cầu khi đang chờ duyệt")
	}

	_, err = s.repository.UpdateReturnRequestStatus(ctx, &dto.UpdateReturnRequestStatusParams{
		ReturnRequestId: input.ReturnRequestId,
		Status:          returnEnumV1.ReturnStatusCANCELLED,
	})
	if err != nil {
		return s.grpc.MapDBToGRPC(err, "Lỗi khi huỷ yêu cầu trả hàng")
	}
	return nil
}

func (s *service) transitionStatus(ctx context.Context, returnRequestId uuid.UUID, fromStatus, toStatus returnEnumV1.ReturnStatus, adminNote *string) (*dto.GetReturnRequestByIdResponse, error) {
	row, err := s.repository.GetReturnRequestById(ctx, &dto.GetReturnRequestByIdParams{ReturnRequestId: returnRequestId})
	if err != nil {
		if errors.Is(err, ErrReturnRequestNotFound) {
			return nil, s.grpc.NotFound("Yêu cầu trả hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy yêu cầu trả hàng")
	}
	if row.Status != fromStatus {
		return nil, s.grpc.FailedPrecondition("Trạng thái yêu cầu không hợp lệ để chuyển sang trạng thái tiếp theo")
	}

	updated, err := s.repository.UpdateReturnRequestStatus(ctx, &dto.UpdateReturnRequestStatusParams{
		ReturnRequestId: returnRequestId,
		Status:          toStatus,
		AdminNote:       adminNote,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi cập nhật trạng thái yêu cầu trả hàng")
	}

	items, err := s.repository.ListReturnRequestItems(ctx, &dto.ListReturnRequestItemsParams{ReturnRequestId: returnRequestId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy item của yêu cầu trả hàng")
	}

	return &dto.GetReturnRequestByIdResponse{
		ReturnRequest: rowToReturnRequest(updated),
		Items:         itemRowsToResponse(items),
	}, nil
}

func (s *service) transitionOrderStatus(ctx context.Context, orderId uuid.UUID, toStatus orderEnumV1.OrderStatus) (*orderDtoV1.UpdateOrderStatusByIdResult, error) {
	order, err := s.orderRepository.GetOrderById(ctx, &orderDtoV1.GetOrderByIdParams{OrderId: orderId})
	if err != nil {
		return nil, err
	}
	if !orderEnumV1.CanTransitionOrder(order.Status, toStatus) {
		return nil, errors.New("không thể chuyển trạng thái đơn hàng")
	}
	return s.orderRepository.UpdateOrderStatusById(ctx, &orderDtoV1.UpdateOrderStatusByIdParams{
		Status:     toStatus,
		FromStatus: order.Status,
		OrderId:    orderId,
	})
}

func normalizePagination(pr *sharedDto.PaginationRequest) (int64, int64, int64) {
	if pr == nil {
		return 1, 10, 0
	}
	var page int64 = 1
	var limit int64 = 10
	if pr.Page != nil {
		page = *pr.Page
	}
	if pr.Limit != nil {
		limit = *pr.Limit
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return page, limit, (page - 1) * limit
}

func rowToReturnRequest(r *dto.ReturnRequestRow) *dto.ReturnRequest {
	if r == nil {
		return nil
	}
	return &dto.ReturnRequest{
		ReturnRequestId: r.ReturnRequestId,
		OrderId:         r.OrderId,
		UserId:          r.UserId,
		Status:          r.Status,
		ReasonCode:      r.ReasonCode,
		ReasonText:      r.ReasonText,
		Photos:          r.Photos,
		AdminNote:       r.AdminNote,
		RefundMethod:    r.RefundMethod,
		RefundAmount:    r.RefundAmount,
		CreatedAt:       r.CreatedAt,
		UpdatedAt:       r.UpdatedAt,
	}
}

func itemRowsToResponse(items []*dto.ListReturnRequestItemsResult) []*dto.ReturnRequestItem {
	out := make([]*dto.ReturnRequestItem, len(items))
	for i, it := range items {
		out[i] = &dto.ReturnRequestItem{
			ReturnRequestItemId: it.ReturnRequestItemId,
			ReturnRequestId:     it.ReturnRequestId,
			OrderItemId:         it.OrderItemId,
			Quantity:            it.Quantity,
			ItemCondition:       it.ItemCondition,
			CreatedAt:           it.CreatedAt,
			ProductId:           it.ProductId,
			VariantId:           it.VariantId,
			ProductName:         it.ProductName,
			Sku:                 it.Sku,
			ItemImages:          it.ItemImages,
			FinalPrice:          it.FinalPrice,
			PurchasedQuantity:   it.PurchasedQuantity,
		}
	}
	return out
}
