package v1

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	productV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/product/v1"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderEnum "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1"
	paymentDto "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	paymentEnum "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1"
	shipmentDto "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	shipmentEnum "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

const (
	defaultPage  int64 = 1
	defaultLimit int64 = 10
)

type ServiceDeps struct {
	OrderRepository    Repository
	PaymentRepository  PaymentRepository
	ShipmentRepository ShipmentRepository
	ProductClient      productV1.Client
	Tx                 db.TxManager
	Grpc               *grpc.Error
}

type PaymentRepository interface {
	CreatePayment(context.Context, *paymentDto.CreatePaymentParams) (*paymentDto.CreatePaymentResult, error)
	GetPaymentByOrderId(context.Context, *paymentDto.GetPaymentByOrderIdParams) (*paymentDto.PaymentResponse, error)
}

type ShipmentRepository interface {
	CreateShipment(context.Context, *shipmentDto.CreateShipmentParams) (*shipmentDto.CreateShipmentResult, error)
	GetShipmentByOrderId(context.Context, *shipmentDto.GetShipmentByOrderIdParams) (*shipmentDto.ShipmentResponse, error)
}

type Service interface {
	CreateOrder(context.Context, *dto.CreateOrderInput, metadata.RequestMetadata) (*dto.CreateOrderResponse, error)
	CreateExchangeOrder(context.Context, *dto.CreateExchangeOrderInput, metadata.RequestMetadata) (*dto.CreateExchangeOrderResponse, error)
	CreateReturnOrder(context.Context, *dto.CreateReturnOrderInput, metadata.RequestMetadata) (*dto.CreateReturnOrderResponse, error)
	GetOrder(context.Context, *dto.GetOrderInput, metadata.RequestMetadata) (*dto.GetOrderResponse, error)
	GetOrderRelationsByOrderId(context.Context, *dto.GetOrderRelationsByOrderIdInput, metadata.RequestMetadata) (*dto.GetOrderRelationsByOrderIdResponse, error)
	ListMyOrders(context.Context, *dto.ListMyOrdersInput, metadata.RequestMetadata) (*dto.ListMyOrdersResponse, error)
	CancelOrder(context.Context, *dto.CancelOrderInput, metadata.RequestMetadata) (*dto.CancelOrderResponse, error)
	ListOrders(context.Context, *dto.ListOrdersInput, metadata.RequestMetadata) (*dto.ListOrdersResponse, error)
	UpdateOrderStatus(context.Context, *dto.UpdateOrderStatusInput, metadata.RequestMetadata) (*dto.UpdateOrderStatusResponse, error)
	SoftDeleteOrder(context.Context, *dto.SoftDeleteOrderInput, metadata.RequestMetadata) (*dto.SoftDeleteOrderResponse, error)
	RestoreOrder(context.Context, *dto.RestoreOrderInput, metadata.RequestMetadata) (*dto.RestoreOrderResponse, error)
}

type service struct {
	orderRepository    Repository
	paymentRepository  PaymentRepository
	shipmentRepository ShipmentRepository
	productClient      productV1.Client
	tx                 db.TxManager
	grpc               *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		orderRepository:    deps.OrderRepository,
		paymentRepository:  deps.PaymentRepository,
		shipmentRepository: deps.ShipmentRepository,
		productClient:      deps.ProductClient,
		tx:                 deps.Tx,
		grpc:               deps.Grpc,
	}
}

func (s *service) CreateOrder(ctx context.Context, input *dto.CreateOrderInput, md metadata.RequestMetadata) (*dto.CreateOrderResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để tạo đơn hàng")
	}

	orderItems, err := parseCreateOrderItems(input.OrderItems)
	if err != nil {
		return nil, s.grpc.InvalidArgument("Danh sách sản phẩm trong đơn hàng không hợp lệ")
	}

	shipmentAddress, err := encodeShipmentAddress(input.ShipmentAddress)
	if err != nil {
		return nil, s.grpc.InvalidArgument("Địa chỉ giao hàng không hợp lệ")
	}

	productIds := uniqueProductIds(orderItems)
	productResp, err := s.productClient.GetProductsByIds(ctx, productIds)
	if err != nil {
		return nil, err
	}

	variantMap := buildVariantMap(productResp)

	var totalProductsPrice int64
	for _, item := range orderItems {
		variant, ok := variantMap[item.VariantId]
		if !ok {
			return nil, s.grpc.NotFound("Biến thể sản phẩm không tồn tại")
		}
		totalProductsPrice += variant.Price * item.Quantity
	}

	finalAmount := totalProductsPrice
	var orderResult *dto.CreateOrderResult
	orderItemResults := make([]*dto.CreateOrderItemResult, 0, len(orderItems))

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		orderRepository := NewRepository(q, &dto.RepositoryMapperImpl{})
		paymentRepository := paymentV1.NewRepository(q, &paymentDto.RepositoryMapperImpl{})
		shipmentRepository := shipmentV1.NewRepository(q, &shipmentDto.RepositoryMapperImpl{})

		orderResult, err = orderRepository.CreateOrder(ctx, &dto.CreateOrderParams{
			UserId:             md.UserId,
			OrderType:          orderEnum.OrderTypeSTANDARD,
			TotalProductsPrice: totalProductsPrice,
			ShipmentFee:        0,
			VoucherDiscount:    0,
			PointDiscount:      0,
			FinalAmount:        finalAmount,
			ShipmentAddress:    shipmentAddress,
			PaymentMethod:      input.PaymentMethod,
			Note:               input.Note,
		})
		if err != nil {
			return err
		}

		for _, item := range orderItems {
			variant := variantMap[item.VariantId]
			createdItem, err := orderRepository.CreateOrderItem(ctx, &dto.CreateOrderItemParams{
				OrderId:         orderResult.OrderId,
				ProductId:       variant.ProductId,
				VariantId:       variant.VariantId,
				ProductName:     variant.ProductName,
				Sku:             variant.Sku,
				Images:          variant.Images,
				OriginalPrice:   variant.Price,
				AppliedDiscount: 0,
				FinalPrice:      variant.Price,
				Quantity:        item.Quantity,
				ItemType:        orderEnum.ItemTypeSALE,
			})
			if err != nil {
				return err
			}

			orderItemResults = append(orderItemResults, createdItem)
		}

		_, err = paymentRepository.CreatePayment(ctx, &paymentDto.CreatePaymentParams{
			OrderId: orderResult.OrderId,
			Method:  input.PaymentMethod,
			Status:  paymentEnum.PaymentStatus_PENDING,
			Amount:  finalAmount,
		})
		if err != nil {
			return err
		}

		_, err = shipmentRepository.CreateShipment(ctx, &shipmentDto.CreateShipmentParams{
			OrderId: orderResult.OrderId,
			Status:  shipmentEnum.ShipmentStatus_PENDING,
		})
		return err
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo đơn hàng")
	}

	order := orderResponseFromCreateOrderResult(orderResult)
	payment, err := s.paymentRepository.GetPaymentByOrderId(ctx, &paymentDto.GetPaymentByOrderIdParams{OrderId: orderResult.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy thanh toán của đơn hàng")
	}

	shipment, err := s.shipmentRepository.GetShipmentByOrderId(ctx, &shipmentDto.GetShipmentByOrderIdParams{OrderId: orderResult.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy vận chuyển của đơn hàng")
	}

	return &dto.CreateOrderResponse{
		OrderDetail: &dto.OrderDetailResponse{
			Order:      order,
			OrderItems: orderItemResponsesFromCreateOrderItemResults(orderItemResults),
			Relations:  []*dto.OrderRelationResponse{},
			Payment:    payment,
			Shipment:   shipment,
		},
	}, nil
}

func (s *service) CreateExchangeOrder(ctx context.Context, input *dto.CreateExchangeOrderInput, md metadata.RequestMetadata) (*dto.CreateExchangeOrderResponse, error) {
	return nil, s.grpc.Unimplemented("Tạo đơn đổi hàng sẽ được nối với inventory/product ở batch tiếp theo")
}

func (s *service) CreateReturnOrder(ctx context.Context, input *dto.CreateReturnOrderInput, md metadata.RequestMetadata) (*dto.CreateReturnOrderResponse, error) {
	return nil, s.grpc.Unimplemented("Tạo đơn trả hàng sẽ được nối với refund/payment ở batch tiếp theo")
}

func (s *service) GetOrder(ctx context.Context, input *dto.GetOrderInput, md metadata.RequestMetadata) (*dto.GetOrderResponse, error) {
	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	includeDeleted := boolValue(input.IncludeDeleted)
	var order *dto.OrderResponse

	if md.UserId == uuid.Nil || includeDeleted {
		result, err := s.orderRepository.GetOrderById(ctx, &dto.GetOrderByIdParams{
			OrderId:        orderId,
			IncludeDeleted: includeDeleted,
		})
		if err != nil {
			return nil, s.mapOrderError(err)
		}
		order = orderResponseFromGetOrderByIdResult(result)
	} else {
		result, err := s.orderRepository.GetOrderByIdAndUserId(ctx, &dto.GetOrderByIdAndUserIdParams{
			OrderId:        orderId,
			UserId:         md.UserId,
			IncludeDeleted: includeDeleted,
		})
		if err != nil {
			return nil, s.mapOrderError(err)
		}
		order = orderResponseFromGetOrderByIdAndUserIdResult(result)
	}

	detail, err := s.buildOrderDetail(ctx, order, orderId)
	if err != nil {
		return nil, err
	}

	return &dto.GetOrderResponse{OrderDetail: detail}, nil
}

func (s *service) GetOrderRelationsByOrderId(ctx context.Context, input *dto.GetOrderRelationsByOrderIdInput, md metadata.RequestMetadata) (*dto.GetOrderRelationsByOrderIdResponse, error) {
	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	page, limit, offset, order := resolvePagination(input.PaginationRequest)
	orderBy := stringValue(input.OrderBy, "created_at")

	relations, err := s.orderRepository.GetOrderRelationsByOrderId(ctx, &dto.GetOrderRelationsByOrderIdParams{
		OrderId: orderId,
		OrderBy: orderBy,
		Order:   order,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quan hệ đơn hàng")
	}

	total, err := s.orderRepository.CountOrderRelationsByOrderId(ctx, &dto.CountOrderRelationsByOrderIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm quan hệ đơn hàng")
	}

	return &dto.GetOrderRelationsByOrderIdResponse{
		Relations:          orderRelationResponsesFromGetOrderRelationsByOrderIdResults(relations),
		PaginationResponse: pagination(page, limit, total),
	}, nil
}

func (s *service) ListMyOrders(ctx context.Context, input *dto.ListMyOrdersInput, md metadata.RequestMetadata) (*dto.ListMyOrdersResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để xem đơn hàng")
	}

	page, limit, offset, order := resolvePagination(input.PaginationRequest)
	orderBy := stringValue(input.OrderBy, "created_at")

	orders, err := s.orderRepository.ListMyOrders(ctx, &dto.ListMyOrdersParams{
		UserId:         md.UserId,
		Status:         input.Status,
		OrderType:      input.OrderType,
		PaymentMethod:  input.PaymentMethod,
		PaymentStatus:  input.PaymentStatus,
		ShipmentStatus: input.ShipmentStatus,
		OrderBy:        orderBy,
		Order:          order,
		Offset:         offset,
		Limit:          limit,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách đơn hàng")
	}

	total, err := s.orderRepository.CountMyOrders(ctx, &dto.CountMyOrdersParams{
		UserId:         md.UserId,
		Status:         input.Status,
		OrderType:      input.OrderType,
		PaymentMethod:  input.PaymentMethod,
		PaymentStatus:  input.PaymentStatus,
		ShipmentStatus: input.ShipmentStatus,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm đơn hàng")
	}

	return &dto.ListMyOrdersResponse{
		Orders:             orderResponsesFromListMyOrdersResults(orders),
		PaginationResponse: pagination(page, limit, total),
	}, nil
}

func (s *service) CancelOrder(ctx context.Context, input *dto.CancelOrderInput, md metadata.RequestMetadata) (*dto.CancelOrderResponse, error) {
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để huỷ đơn hàng")
	}

	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	existingOrder, err := s.orderRepository.GetOrderByIdAndUserId(ctx, &dto.GetOrderByIdAndUserIdParams{
		OrderId: orderId,
		UserId:  md.UserId,
	})
	if err != nil {
		return nil, s.mapOrderError(err)
	}

	if existingOrder.Status != orderEnum.OrderStatusPENDING && existingOrder.Status != orderEnum.OrderStatusCONFIRMED {
		return nil, s.grpc.FailedPrecondition("Chỉ có thể huỷ đơn hàng đang chờ xác nhận hoặc đã xác nhận")
	}

	updatedOrder, err := s.orderRepository.UpdateOrderStatusById(ctx, &dto.UpdateOrderStatusByIdParams{
		OrderId: orderId,
		Status:  orderEnum.OrderStatusCANCELLED,
		Reason:  input.Reason,
	})
	if err != nil {
		return nil, s.mapOrderError(err)
	}

	return &dto.CancelOrderResponse{Order: orderResponseFromUpdateOrderStatusByIdResult(updatedOrder)}, nil
}

func (s *service) ListOrders(ctx context.Context, input *dto.ListOrdersInput, md metadata.RequestMetadata) (*dto.ListOrdersResponse, error) {
	page, limit, offset, order := resolvePagination(input.PaginationRequest)
	orderBy := stringValue(input.OrderBy, "created_at")
	includeDeleted := boolValue(input.IncludeDeleted)

	userId := input.UserId

	params := &dto.ListOrdersParams{
		IncludeDeleted: includeDeleted,
		UserId:         userId,
		Status:         input.Status,
		OrderType:      input.OrderType,
		PaymentMethod:  input.PaymentMethod,
		PaymentStatus:  input.PaymentStatus,
		ShipmentStatus: input.ShipmentStatus,
		OrderBy:        orderBy,
		Order:          order,
		Offset:         offset,
		Limit:          limit,
	}

	orders, err := s.orderRepository.ListOrders(ctx, params)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách đơn hàng")
	}

	total, err := s.orderRepository.CountOrders(ctx, &dto.CountOrdersParams{
		IncludeDeleted: includeDeleted,
		UserId:         userId,
		Status:         input.Status,
		OrderType:      input.OrderType,
		PaymentMethod:  input.PaymentMethod,
		PaymentStatus:  input.PaymentStatus,
		ShipmentStatus: input.ShipmentStatus,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm đơn hàng")
	}

	return &dto.ListOrdersResponse{
		Orders:             orderResponsesFromListOrdersResults(orders),
		PaginationResponse: pagination(page, limit, total),
	}, nil
}

func (s *service) UpdateOrderStatus(ctx context.Context, input *dto.UpdateOrderStatusInput, md metadata.RequestMetadata) (*dto.UpdateOrderStatusResponse, error) {
	if input.Status == orderEnum.OrderStatusUNSPECIFIED {
		return nil, s.grpc.InvalidArgument("Trạng thái đơn hàng không hợp lệ")
	}

	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	updatedOrder, err := s.orderRepository.UpdateOrderStatusById(ctx, &dto.UpdateOrderStatusByIdParams{
		OrderId: orderId,
		Status:  input.Status,
		Reason:  input.Reason,
	})
	if err != nil {
		return nil, s.mapOrderError(err)
	}

	return &dto.UpdateOrderStatusResponse{Order: orderResponseFromUpdateOrderStatusByIdResult(updatedOrder)}, nil
}

func (s *service) SoftDeleteOrder(ctx context.Context, input *dto.SoftDeleteOrderInput, md metadata.RequestMetadata) (*dto.SoftDeleteOrderResponse, error) {
	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	deletedOrder, err := s.orderRepository.SoftDeleteOrderById(ctx, &dto.SoftDeleteOrderByIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.mapOrderError(err)
	}

	return &dto.SoftDeleteOrderResponse{Order: orderResponseFromSoftDeleteOrderByIdResult(deletedOrder)}, nil
}

func (s *service) RestoreOrder(ctx context.Context, input *dto.RestoreOrderInput, md metadata.RequestMetadata) (*dto.RestoreOrderResponse, error) {
	orderId := input.OrderId
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	restoredOrder, err := s.orderRepository.RestoreOrderById(ctx, &dto.RestoreOrderByIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.mapOrderError(err)
	}

	return &dto.RestoreOrderResponse{Order: orderResponseFromRestoreOrderByIdResult(restoredOrder)}, nil
}

func (s *service) buildOrderDetail(ctx context.Context, order *dto.OrderResponse, orderId uuid.UUID) (*dto.OrderDetailResponse, error) {
	items, err := s.orderRepository.GetOrderItemsByOrderId(ctx, &dto.GetOrderItemsByOrderIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong đơn hàng")
	}

	payment, _ := s.paymentRepository.GetPaymentByOrderId(ctx, &paymentDto.GetPaymentByOrderIdParams{OrderId: orderId})
	shipment, _ := s.shipmentRepository.GetShipmentByOrderId(ctx, &shipmentDto.GetShipmentByOrderIdParams{OrderId: orderId})

	return &dto.OrderDetailResponse{
		Order:      order,
		OrderItems: orderItemResponsesFromGetOrderItemsByOrderIdResults(items),
		Relations:  []*dto.OrderRelationResponse{},
		Payment:    payment,
		Shipment:   shipment,
	}, nil
}

func (s *service) mapOrderError(err error) error {
	if errors.Is(err, ErrOrderNotFound) {
		return s.grpc.NotFound("Đơn hàng không tồn tại")
	}
	return s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
}

type createOrderItemInput struct {
	ProductId uuid.UUID
	VariantId uuid.UUID
	Quantity  int64
}

type variantInfo struct {
	VariantId   uuid.UUID
	ProductId   uuid.UUID
	ProductName string
	Sku         string
	Price       int64
	Images      []string
}

func parseCreateOrderItems(items []*dto.CreateOrderInput_CreateOrderItem) ([]*createOrderItemInput, error) {
	results := make([]*createOrderItemInput, 0, len(items))
	for _, item := range items {
		if item == nil || item.ProductId == uuid.Nil || item.VariantId == uuid.Nil || item.Quantity <= 0 {
			return nil, errors.New("invalid order item")
		}

		results = append(results, &createOrderItemInput{
			ProductId: item.ProductId,
			VariantId: item.VariantId,
			Quantity:  item.Quantity,
		})
	}
	return results, nil
}

func uniqueProductIds(items []*createOrderItemInput) []uuid.UUID {
	productIdSet := map[uuid.UUID]struct{}{}
	for _, item := range items {
		productIdSet[item.ProductId] = struct{}{}
	}

	productIds := make([]uuid.UUID, 0, len(productIdSet))
	for productId := range productIdSet {
		productIds = append(productIds, productId)
	}
	return productIds
}

func buildVariantMap(res *productV1.GetProductsByIdsResponse) map[uuid.UUID]*variantInfo {
	variantMap := map[uuid.UUID]*variantInfo{}
	if res == nil {
		return variantMap
	}

	for _, productWithVariants := range res.Products {
		if productWithVariants.Product == nil {
			continue
		}

		for _, variant := range productWithVariants.Variants {
			variantMap[variant.VariantId] = &variantInfo{
				VariantId:   variant.VariantId,
				ProductId:   productWithVariants.Product.ProductId,
				ProductName: productWithVariants.Product.Name,
				Sku:         variant.Sku,
				Price:       variant.Price,
				Images:      variant.Images,
			}
		}
	}
	return variantMap
}

func resolvePagination(p *grpcDto.PaginationRequest) (page int64, limit int64, offset int64, order string) {
	page = defaultPage
	limit = defaultLimit
	order = "DESC"

	if p != nil {
		if p.Page != nil && *p.Page > 0 {
			page = *p.Page
		}
		if p.Limit != nil && *p.Limit > 0 {
			limit = *p.Limit
		}
		if p.Order != nil {
			order = p.Order.String()
		}
	}

	offset = (page - 1) * limit
	return page, limit, offset, order
}

func pagination(page int64, limit int64, total int64) *grpcDto.PaginationResponse {
	totalPages := int64(0)
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}

	return &grpcDto.PaginationResponse{
		CurrentPage: page,
		PageSize:    limit,
		TotalItems:  total,
		TotalPages:  totalPages,
	}
}

func stringValue(value *string, fallback string) string {
	if value == nil || *value == "" {
		return fallback
	}
	return *value
}

func boolValue(value *bool) bool {
	return value != nil && *value
}

func timePtr(value time.Time) *time.Time {
	v := value
	return &v
}

func uuidPtr(value *uuid.UUID) *uuid.UUID {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}

func encodeShipmentAddress(address *dto.ShipmentAddressInput) ([]byte, error) {
	if address == nil {
		return nil, nil
	}
	return json.Marshal(address)
}

func decodeShipmentAddress(data []byte) *dto.ShipmentAddressRequest {
	if len(data) == 0 {
		return nil
	}

	var address dto.ShipmentAddressRequest
	if err := json.Unmarshal(data, &address); err != nil {
		return nil
	}
	return &address
}

func orderResponseFromCreateOrderResult(result *dto.CreateOrderResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponseFromGetOrderByIdResult(result *dto.GetOrderByIdResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponseFromGetOrderByIdAndUserIdResult(result *dto.GetOrderByIdAndUserIdResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponseFromUpdateOrderStatusByIdResult(result *dto.UpdateOrderStatusByIdResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponseFromSoftDeleteOrderByIdResult(result *dto.SoftDeleteOrderByIdResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponseFromRestoreOrderByIdResult(result *dto.RestoreOrderByIdResult) *dto.OrderResponse {
	if result == nil {
		return nil
	}
	return &dto.OrderResponse{
		OrderId:            result.OrderId,
		UserId:             result.UserId,
		Status:             result.Status,
		OrderType:          result.OrderType,
		TotalProductsPrice: result.TotalProductsPrice,
		ShipmentFee:        result.ShipmentFee,
		VoucherDiscount:    result.VoucherDiscount,
		PointDiscount:      result.PointDiscount,
		FinalAmount:        result.FinalAmount,
		ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
		PaymentMethod:      result.PaymentMethod,
		Note:               result.Note,
		Reason:             result.Reason,
		CreatedAt:          timePtr(result.CreatedAt),
		UpdatedAt:          timePtr(result.UpdatedAt),
		DeletedAt:          result.DeletedAt,
	}
}

func orderResponsesFromListMyOrdersResults(results []*dto.ListMyOrdersResult) []*dto.OrderResponse {
	orders := make([]*dto.OrderResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		orders = append(orders, &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          timePtr(result.CreatedAt),
			UpdatedAt:          timePtr(result.UpdatedAt),
			DeletedAt:          result.DeletedAt,
		})
	}
	return orders
}

func orderResponsesFromListOrdersResults(results []*dto.ListOrdersResult) []*dto.OrderResponse {
	orders := make([]*dto.OrderResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		orders = append(orders, &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    decodeShipmentAddress(result.ShipmentAddress),
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          timePtr(result.CreatedAt),
			UpdatedAt:          timePtr(result.UpdatedAt),
			DeletedAt:          result.DeletedAt,
		})
	}
	return orders
}

func orderItemResponsesFromCreateOrderItemResults(results []*dto.CreateOrderItemResult) []*dto.OrderItemResponse {
	items := make([]*dto.OrderItemResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		items = append(items, &dto.OrderItemResponse{
			OrderItemId:     result.OrderItemId,
			OrderId:         result.OrderId,
			ProductId:       result.ProductId,
			VariantId:       result.VariantId,
			ProductName:     result.ProductName,
			Sku:             result.Sku,
			Images:          result.Images,
			OriginalPrice:   result.OriginalPrice,
			AppliedDiscount: result.AppliedDiscount,
			FinalPrice:      result.FinalPrice,
			Quantity:        result.Quantity,
			ItemType:        result.ItemType,
			LinkedItemId:    uuidPtr(result.LinkedItemId),
			CreatedAt:       timePtr(result.CreatedAt),
		})
	}
	return items
}

func orderItemResponsesFromGetOrderItemsByOrderIdResults(results []*dto.GetOrderItemsByOrderIdResult) []*dto.OrderItemResponse {
	items := make([]*dto.OrderItemResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		items = append(items, &dto.OrderItemResponse{
			OrderItemId:     result.OrderItemId,
			OrderId:         result.OrderId,
			ProductId:       result.ProductId,
			VariantId:       result.VariantId,
			ProductName:     result.ProductName,
			Sku:             result.Sku,
			Images:          result.Images,
			OriginalPrice:   result.OriginalPrice,
			AppliedDiscount: result.AppliedDiscount,
			FinalPrice:      result.FinalPrice,
			Quantity:        result.Quantity,
			ItemType:        result.ItemType,
			LinkedItemId:    uuidPtr(result.LinkedItemId),
			CreatedAt:       timePtr(result.CreatedAt),
		})
	}
	return items
}

func orderRelationResponsesFromGetOrderRelationsByOrderIdResults(results []*dto.GetOrderRelationsByOrderIdResult) []*dto.OrderRelationResponse {
	relations := make([]*dto.OrderRelationResponse, 0, len(results))
	for _, result := range results {
		if result == nil {
			continue
		}
		relations = append(relations, &dto.OrderRelationResponse{
			RelationId:    result.RelationId,
			SourceOrderId: result.SourceOrderId,
			TargetOrderId: result.TargetOrderId,
			Type:          result.Type,
			CreatedAt:     timePtr(result.CreatedAt),
		})
	}
	return relations
}
