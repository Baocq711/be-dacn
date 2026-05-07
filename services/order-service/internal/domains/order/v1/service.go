package v1

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
	cartV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/cart/v1"
	productV1 "github.com/Baocq711/be-dacn/order-service/internal/clients/product/v1"
	"github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/dto"
	orderEnum "github.com/Baocq711/be-dacn/order-service/internal/domains/order/v1/enum"
	paymentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1"
	paymentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/dto"
	paymentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/payment/v1/enum"
	shipmentV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1"
	shipmentDtoV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/dto"
	shipmentEnumV1 "github.com/Baocq711/be-dacn/order-service/internal/domains/shipment/v1/enum"
	"github.com/Baocq711/be-dacn/order-service/internal/platform/db"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/grpc"
	grpcDto "github.com/Baocq711/be-dacn/shared/pkg/grpc/dto"
	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/google/uuid"
)

type ServiceDeps struct {
	Repository               Repository
	PaymentRepository        PaymentRepository
	ShipmentRepository       ShipmentRepository
	RepositoryMapper         dto.RepositoryMapper
	PaymentRepositoryMapper  paymentDtoV1.RepositoryMapper
	ShipmentRepositoryMapper shipmentDtoV1.RepositoryMapper
	ProductClient            productV1.Client
	CartClient               cartV1.Client
	Tx                       db.TxManager
	Grpc                     *grpc.Error
}

type PaymentRepository interface {
	CreatePayment(context.Context, *paymentDtoV1.CreatePaymentParams) (*paymentDtoV1.CreatePaymentResult, error)
	GetPaymentByOrderId(context.Context, *paymentDtoV1.GetPaymentByOrderIdParams) (*paymentDtoV1.GetPaymentByOrderIdResult, error)
}

type ShipmentRepository interface {
	CreateShipment(context.Context, *shipmentDtoV1.CreateShipmentParams) (*shipmentDtoV1.CreateShipmentResult, error)
	GetShipmentByOrderId(context.Context, *shipmentDtoV1.GetShipmentByOrderIdParams) (*shipmentDtoV1.GetShipmentByOrderIdResult, error)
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
	repository               Repository
	paymentRepository        PaymentRepository
	shipmentRepository       ShipmentRepository
	repositoryMapper         dto.RepositoryMapper
	paymentRepositoryMapper  paymentDtoV1.RepositoryMapper
	shipmentRepositoryMapper shipmentDtoV1.RepositoryMapper
	productClient            productV1.Client
	cartClient               cartV1.Client
	tx                       db.TxManager
	grpc                     *grpc.Error
}

func NewService(deps ServiceDeps) Service {
	return &service{
		repository:               deps.Repository,
		paymentRepository:        deps.PaymentRepository,
		shipmentRepository:       deps.ShipmentRepository,
		repositoryMapper:         deps.RepositoryMapper,
		paymentRepositoryMapper:  deps.PaymentRepositoryMapper,
		shipmentRepositoryMapper: deps.ShipmentRepositoryMapper,
		productClient:            deps.ProductClient,
		cartClient:               deps.CartClient,
		tx:                       deps.Tx,
		grpc:                     deps.Grpc,
	}
}

func (s *service) CreateOrder(ctx context.Context, input *dto.CreateOrderInput, md metadata.RequestMetadata) (*dto.CreateOrderResponse, error) {
	var shipmentAddress []byte
	if input.ShipmentAddress != nil {
		var err error
		shipmentAddress, err = json.Marshal(input.ShipmentAddress)
		if err != nil {
			return nil, s.grpc.InvalidArgument("Địa chỉ giao hàng không hợp lệ")
		}
	}

	orderItems := input.OrderItems
	shouldCheckoutCart := false
	if input.CartId != nil {
		cartResponse, err := s.cartClient.GetCartForCheckout(ctx, &cartV1.GetCartForCheckoutRequest{
			CartId: *input.CartId,
			UserId: md.UserId,
		})
		if err != nil {
			if errors.Is(err, cartV1.ErrGetCartForCheckoutFailed) {
				return nil, s.grpc.FailedPrecondition("Không thể lấy giỏ hàng để checkout")
			}
			if errors.Is(err, cartV1.ErrInvalidCartResponse) {
				return nil, s.grpc.Internal("Dữ liệu giỏ hàng không hợp lệ")
			}
			return nil, s.grpc.Unavailable("Không thể kết nối cart-service")
		}
		if cartResponse == nil || cartResponse.CartDetail == nil || len(cartResponse.CartDetail.CartItems) == 0 {
			return nil, s.grpc.FailedPrecondition("Giỏ hàng đang trống")
		}

		orderItems = make([]*dto.CreateOrderInput_CreateOrderItem, 0, len(cartResponse.CartDetail.CartItems))
		for _, item := range cartResponse.CartDetail.CartItems {
			if item == nil {
				continue
			}
			orderItems = append(orderItems, &dto.CreateOrderInput_CreateOrderItem{
				VariantId: item.VariantId,
				Quantity:  item.Quantity,
			})
		}
		shouldCheckoutCart = true
	}

	if len(orderItems) == 0 {
		return nil, s.grpc.InvalidArgument("Đơn hàng phải có ít nhất một sản phẩm")
	}

	variantIdSet := map[uuid.UUID]struct{}{}
	for _, item := range orderItems {
		if item != nil {
			variantIdSet[item.VariantId] = struct{}{}
		}
	}
	variantIds := make([]uuid.UUID, 0, len(variantIdSet))
	for id := range variantIdSet {
		variantIds = append(variantIds, id)
	}

	variantResp, err := s.productClient.GetVariantsByIds(ctx, variantIds)
	if err != nil {
		return nil, err
	}

	variantMap := map[uuid.UUID]*productV1.Variant{}
	if variantResp != nil {
		for _, v := range variantResp.Variants {
			if v != nil {
				variantMap[v.VariantId] = v
			}
		}
	}

	var totalProductsPrice int64
	for _, item := range orderItems {
		if item == nil {
			continue
		}
		variant, ok := variantMap[item.VariantId]
		if !ok {
			return nil, s.grpc.NotFound("Biến thể sản phẩm không tồn tại")
		}
		totalProductsPrice += variant.Price * item.Quantity
	}

	finalAmount := totalProductsPrice
	var orderResult *dto.CreateOrderResult
	orderItemResults := make([]*dto.CreateOrderItemResult, 0, len(orderItems))

	err = s.tx.ExecTx(ctx, func(querier sqlc.Querier) error {
		repository := NewRepository(querier, s.repositoryMapper)
		paymentRepository := paymentV1.NewRepository(querier, s.paymentRepositoryMapper)
		shipmentRepository := shipmentV1.NewRepository(querier, s.shipmentRepositoryMapper)

		var txErr error
		orderResult, txErr = repository.CreateOrder(ctx, &dto.CreateOrderParams{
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
		if txErr != nil {
			return txErr
		}

		for _, item := range orderItems {
			if item == nil {
				continue
			}
			variant := variantMap[item.VariantId]
			createdItem, txErr := repository.CreateOrderItem(ctx, &dto.CreateOrderItemParams{
				OrderId:         orderResult.OrderId,
				ProductId:       variant.ProductId,
				VariantId:       variant.VariantId,
				ProductName:     variant.Name,
				Sku:             variant.Sku,
				Images:          variant.Images,
				OriginalPrice:   variant.Price,
				AppliedDiscount: 0,
				FinalPrice:      variant.Price,
				Quantity:        item.Quantity,
				ItemType:        orderEnum.ItemTypeSALE,
			})
			if txErr != nil {
				return txErr
			}

			orderItemResults = append(orderItemResults, createdItem)
		}

		_, txErr = paymentRepository.CreatePayment(ctx, &paymentDtoV1.CreatePaymentParams{
			OrderId: orderResult.OrderId,
			Method:  input.PaymentMethod,
			Status:  paymentEnumV1.PaymentStatusPENDING,
			Amount:  finalAmount,
		})
		if txErr != nil {
			return txErr
		}

		_, txErr = shipmentRepository.CreateShipment(ctx, &shipmentDtoV1.CreateShipmentParams{
			OrderId: orderResult.OrderId,
			Status:  shipmentEnumV1.ShipmentStatus_PENDING,
		})
		return txErr
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo đơn hàng")
	}

	if shouldCheckoutCart {
		if err := s.cartClient.ClearCartAfterCheckout(ctx, &cartV1.ClearCartAfterCheckoutRequest{
			CartId: *input.CartId,
			UserId: md.UserId,
		}); err != nil {
			if errors.Is(err, cartV1.ErrClearCartAfterCheckoutFailed) {
				return nil, s.grpc.FailedPrecondition("Không thể cập nhật giỏ hàng sau checkout")
			}
			return nil, s.grpc.Unavailable("Không thể kết nối cart-service")
		}
	}

	var orderShipmentAddr *dto.ShipmentAddressRequest
	if len(orderResult.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(orderResult.ShipmentAddress, &addr); err != nil {
			return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
		}
		orderShipmentAddr = &addr
	}

	order := &dto.OrderResponse{
		OrderId:            orderResult.OrderId,
		UserId:             orderResult.UserId,
		Status:             orderResult.Status,
		OrderType:          orderResult.OrderType,
		TotalProductsPrice: orderResult.TotalProductsPrice,
		ShipmentFee:        orderResult.ShipmentFee,
		VoucherDiscount:    orderResult.VoucherDiscount,
		PointDiscount:      orderResult.PointDiscount,
		FinalAmount:        orderResult.FinalAmount,
		ShipmentAddress:    orderShipmentAddr,
		PaymentMethod:      orderResult.PaymentMethod,
		Note:               orderResult.Note,
		Reason:             orderResult.Reason,
		CreatedAt:          &orderResult.CreatedAt,
		UpdatedAt:          &orderResult.UpdatedAt,
		DeletedAt:          orderResult.DeletedAt,
	}

	payment, err := s.paymentRepository.GetPaymentByOrderId(ctx, &paymentDtoV1.GetPaymentByOrderIdParams{OrderId: orderResult.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy thanh toán của đơn hàng")
	}

	shipment, err := s.shipmentRepository.GetShipmentByOrderId(ctx, &shipmentDtoV1.GetShipmentByOrderIdParams{OrderId: orderResult.OrderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy vận chuyển của đơn hàng")
	}

	orderItemResps := make([]*dto.OrderItemResponse, 0, len(orderItemResults))
	for _, result := range orderItemResults {
		if result == nil {
			continue
		}
		orderItemResps = append(orderItemResps, &dto.OrderItemResponse{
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
			LinkedItemId:    result.LinkedItemId,
			CreatedAt:       &result.CreatedAt,
		})
	}

	return &dto.CreateOrderResponse{
		OrderDetail: &dto.OrderDetailResponse{
			Order:      order,
			OrderItems: orderItemResps,
			Relations:  []*dto.OrderRelationResponse{},
			Payment: &paymentDtoV1.PaymentResponse{
				PaymentId:         payment.PaymentId,
				OrderId:           payment.OrderId,
				Amount:            payment.Amount,
				Status:            payment.Status,
				PaymentMethod:     payment.PaymentMethod,
				TransactionNo:     payment.TransactionNo,
				BankCode:          payment.BankCode,
				CardType:          payment.CardType,
				TxnRef:            payment.TxnRef,
				VnpayResponseCode: payment.VnpayResponseCode,
				CreatedAt:         &payment.CreatedAt,
				UpdatedAt:         &payment.UpdatedAt,
				DeletedAt:         payment.DeletedAt,
				PaidAt:            payment.PaidAt,
			},
			Shipment: &shipmentDtoV1.ShipmentResponse{
				ShipmentId:     shipment.ShipmentId,
				OrderId:        shipment.OrderId,
				Status:         shipment.Status,
				Carrier:        shipment.Carrier,
				TrackingNumber: shipment.TrackingNumber,
				ShippedAt:      shipment.ShippedAt,
				DeliveredAt:    shipment.DeliveredAt,
				CreatedAt:      &shipment.CreatedAt,
				UpdatedAt:      &shipment.UpdatedAt,
				DeletedAt:      shipment.DeletedAt,
			},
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
	includeDeleted := input.IncludeDeleted != nil && *input.IncludeDeleted
	var order *dto.OrderResponse

	if md.UserId == uuid.Nil || includeDeleted {
		result, err := s.repository.GetOrderById(ctx, &dto.GetOrderByIdParams{
			OrderId:        orderId,
			IncludeDeleted: includeDeleted,
		})
		if err != nil {
			if errors.Is(err, ErrOrderNotFound) {
				return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err != nil {
				return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
			}
			shipmentAddr = &addr
		}
		order = &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    shipmentAddr,
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
			DeletedAt:          result.DeletedAt,
		}
	} else {
		result, err := s.repository.GetOrderByIdAndUserId(ctx, &dto.GetOrderByIdAndUserIdParams{
			OrderId:        orderId,
			UserId:         md.UserId,
			IncludeDeleted: includeDeleted,
		})
		if err != nil {
			if errors.Is(err, ErrOrderNotFound) {
				return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
			}
			return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err != nil {
				return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
			}
			shipmentAddr = &addr
		}
		order = &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    shipmentAddr,
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
			DeletedAt:          result.DeletedAt,
		}
	}

	items, err := s.repository.GetOrderItemsByOrderId(ctx, &dto.GetOrderItemsByOrderIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong đơn hàng")
	}

	payment, err := s.paymentRepository.GetPaymentByOrderId(ctx, &paymentDtoV1.GetPaymentByOrderIdParams{
		OrderId:        orderId,
		IncludeDeleted: includeDeleted,
	})
	if err != nil {
		if errors.Is(err, paymentV1.ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán của đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy thanh toán của đơn hàng")
	}

	shipment, err := s.shipmentRepository.GetShipmentByOrderId(ctx, &shipmentDtoV1.GetShipmentByOrderIdParams{
		OrderId:        orderId,
		IncludeDeleted: includeDeleted,
	})
	if err != nil {
		if errors.Is(err, shipmentV1.ErrShipmentNotFound) {
			return nil, s.grpc.NotFound("Vận chuyển của đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy vận chuyển của đơn hàng")
	}

	orderItemResps := make([]*dto.OrderItemResponse, 0, len(items))
	for _, result := range items {
		if result == nil {
			continue
		}
		orderItemResps = append(orderItemResps, &dto.OrderItemResponse{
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
			LinkedItemId:    result.LinkedItemId,
			CreatedAt:       &result.CreatedAt,
		})
	}

	return &dto.GetOrderResponse{
		OrderDetail: &dto.OrderDetailResponse{
			Order:      order,
			OrderItems: orderItemResps,
			Relations:  []*dto.OrderRelationResponse{},
			Payment: &paymentDtoV1.PaymentResponse{
				PaymentId:         payment.PaymentId,
				OrderId:           payment.OrderId,
				Amount:            payment.Amount,
				Status:            payment.Status,
				PaymentMethod:     payment.PaymentMethod,
				TransactionNo:     payment.TransactionNo,
				BankCode:          payment.BankCode,
				CardType:          payment.CardType,
				TxnRef:            payment.TxnRef,
				VnpayResponseCode: payment.VnpayResponseCode,
				CreatedAt:         &payment.CreatedAt,
				UpdatedAt:         &payment.UpdatedAt,
				DeletedAt:         payment.DeletedAt,
				PaidAt:            payment.PaidAt,
			},
			Shipment: &shipmentDtoV1.ShipmentResponse{
				ShipmentId:     shipment.ShipmentId,
				OrderId:        shipment.OrderId,
				Status:         shipment.Status,
				Carrier:        shipment.Carrier,
				TrackingNumber: shipment.TrackingNumber,
				ShippedAt:      shipment.ShippedAt,
				DeliveredAt:    shipment.DeliveredAt,
				CreatedAt:      &shipment.CreatedAt,
				UpdatedAt:      &shipment.UpdatedAt,
				DeletedAt:      shipment.DeletedAt,
			},
		},
	}, nil
}

func (s *service) GetOrderRelationsByOrderId(ctx context.Context, input *dto.GetOrderRelationsByOrderIdInput, md metadata.RequestMetadata) (*dto.GetOrderRelationsByOrderIdResponse, error) {
	orderId := input.OrderId
	var page, limit int64 = 1, 10
	order := "DESC"
	if p := input.PaginationRequest; p != nil {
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
	offset := (page - 1) * limit
	orderBy := "created_at"
	if input.OrderBy != nil && *input.OrderBy != "" {
		orderBy = *input.OrderBy
	}

	relations, err := s.repository.GetOrderRelationsByOrderId(ctx, &dto.GetOrderRelationsByOrderIdParams{
		OrderId: orderId,
		OrderBy: orderBy,
		Order:   order,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy quan hệ đơn hàng")
	}

	total, err := s.repository.CountOrderRelationsByOrderId(ctx, &dto.CountOrderRelationsByOrderIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi đếm quan hệ đơn hàng")
	}

	relationResps := make([]*dto.OrderRelationResponse, 0, len(relations))
	for _, result := range relations {
		if result == nil {
			continue
		}
		relationResps = append(relationResps, &dto.OrderRelationResponse{
			RelationId:    result.RelationId,
			SourceOrderId: result.SourceOrderId,
			TargetOrderId: result.TargetOrderId,
			Type:          result.Type,
			CreatedAt:     &result.CreatedAt,
		})
	}

	var totalPages int64
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.GetOrderRelationsByOrderIdResponse{
		Relations: relationResps,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) ListMyOrders(ctx context.Context, input *dto.ListMyOrdersInput, md metadata.RequestMetadata) (*dto.ListMyOrdersResponse, error) {
	var page, limit int64 = 1, 10
	order := "DESC"
	if p := input.PaginationRequest; p != nil {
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
	offset := (page - 1) * limit
	orderBy := "created_at"
	if input.OrderBy != nil && *input.OrderBy != "" {
		orderBy = *input.OrderBy
	}

	orders, err := s.repository.ListMyOrders(ctx, &dto.ListMyOrdersParams{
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

	total, err := s.repository.CountMyOrders(ctx, &dto.CountMyOrdersParams{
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

	orderResponses := make([]*dto.OrderResponse, 0, len(orders))
	for _, result := range orders {
		if result == nil {
			continue
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err != nil {
				return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
			}
			shipmentAddr = &addr
		}
		orderResponses = append(orderResponses, &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    shipmentAddr,
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
			DeletedAt:          result.DeletedAt,
		})
	}
	var totalPages int64
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.ListMyOrdersResponse{
		Orders: orderResponses,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) CancelOrder(ctx context.Context, input *dto.CancelOrderInput, md metadata.RequestMetadata) (*dto.CancelOrderResponse, error) {
	orderId := input.OrderId
	existingOrder, err := s.repository.GetOrderByIdAndUserId(ctx, &dto.GetOrderByIdAndUserIdParams{
		OrderId: orderId,
		UserId:  md.UserId,
	})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	if existingOrder.Status != orderEnum.OrderStatusPENDING && existingOrder.Status != orderEnum.OrderStatusCONFIRMED {
		return nil, s.grpc.FailedPrecondition("Chỉ có thể huỷ đơn hàng đang chờ xác nhận hoặc đã xác nhận")
	}

	updatedOrder, err := s.repository.UpdateOrderStatusById(ctx, &dto.UpdateOrderStatusByIdParams{
		OrderId: orderId,
		Status:  orderEnum.OrderStatusCANCELLED,
		Reason:  input.Reason,
	})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var cancelShipmentAddr *dto.ShipmentAddressRequest
	if len(updatedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(updatedOrder.ShipmentAddress, &addr); err != nil {
			return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
		}
		cancelShipmentAddr = &addr
	}

	return &dto.CancelOrderResponse{
		Order: &dto.OrderResponse{
			OrderId:            updatedOrder.OrderId,
			UserId:             updatedOrder.UserId,
			Status:             updatedOrder.Status,
			OrderType:          updatedOrder.OrderType,
			TotalProductsPrice: updatedOrder.TotalProductsPrice,
			ShipmentFee:        updatedOrder.ShipmentFee,
			VoucherDiscount:    updatedOrder.VoucherDiscount,
			PointDiscount:      updatedOrder.PointDiscount,
			FinalAmount:        updatedOrder.FinalAmount,
			ShipmentAddress:    cancelShipmentAddr,
			PaymentMethod:      updatedOrder.PaymentMethod,
			Note:               updatedOrder.Note,
			Reason:             updatedOrder.Reason,
			CreatedAt:          &updatedOrder.CreatedAt,
			UpdatedAt:          &updatedOrder.UpdatedAt,
			DeletedAt:          updatedOrder.DeletedAt,
		},
	}, nil
}

func (s *service) ListOrders(ctx context.Context, input *dto.ListOrdersInput, md metadata.RequestMetadata) (*dto.ListOrdersResponse, error) {
	var page, limit int64 = 1, 10
	order := "DESC"
	if p := input.PaginationRequest; p != nil {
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
	offset := (page - 1) * limit
	orderBy := "created_at"
	if input.OrderBy != nil && *input.OrderBy != "" {
		orderBy = *input.OrderBy
	}
	includeDeleted := input.IncludeDeleted != nil && *input.IncludeDeleted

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

	orders, err := s.repository.ListOrders(ctx, params)
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy danh sách đơn hàng")
	}

	total, err := s.repository.CountOrders(ctx, &dto.CountOrdersParams{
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

	orderResponses := make([]*dto.OrderResponse, 0, len(orders))
	for _, result := range orders {
		if result == nil {
			continue
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err != nil {
				return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
			}
			shipmentAddr = &addr
		}
		orderResponses = append(orderResponses, &dto.OrderResponse{
			OrderId:            result.OrderId,
			UserId:             result.UserId,
			Status:             result.Status,
			OrderType:          result.OrderType,
			TotalProductsPrice: result.TotalProductsPrice,
			ShipmentFee:        result.ShipmentFee,
			VoucherDiscount:    result.VoucherDiscount,
			PointDiscount:      result.PointDiscount,
			FinalAmount:        result.FinalAmount,
			ShipmentAddress:    shipmentAddr,
			PaymentMethod:      result.PaymentMethod,
			Note:               result.Note,
			Reason:             result.Reason,
			CreatedAt:          &result.CreatedAt,
			UpdatedAt:          &result.UpdatedAt,
			DeletedAt:          result.DeletedAt,
		})
	}
	var totalPages int64
	if limit > 0 {
		totalPages = (total + limit - 1) / limit
	}
	return &dto.ListOrdersResponse{
		Orders: orderResponses,
		PaginationResponse: &grpcDto.PaginationResponse{
			CurrentPage: page,
			PageSize:    limit,
			TotalItems:  total,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *service) UpdateOrderStatus(ctx context.Context, input *dto.UpdateOrderStatusInput, md metadata.RequestMetadata) (*dto.UpdateOrderStatusResponse, error) {
	orderId := input.OrderId
	updatedOrder, err := s.repository.UpdateOrderStatusById(ctx, &dto.UpdateOrderStatusByIdParams{
		OrderId: orderId,
		Status:  input.Status,
		Reason:  input.Reason,
	})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var updateShipmentAddr *dto.ShipmentAddressRequest
	if len(updatedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(updatedOrder.ShipmentAddress, &addr); err != nil {
			return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
		}
		updateShipmentAddr = &addr
	}

	return &dto.UpdateOrderStatusResponse{Order: &dto.OrderResponse{
		OrderId:            updatedOrder.OrderId,
		UserId:             updatedOrder.UserId,
		Status:             updatedOrder.Status,
		OrderType:          updatedOrder.OrderType,
		TotalProductsPrice: updatedOrder.TotalProductsPrice,
		ShipmentFee:        updatedOrder.ShipmentFee,
		VoucherDiscount:    updatedOrder.VoucherDiscount,
		PointDiscount:      updatedOrder.PointDiscount,
		FinalAmount:        updatedOrder.FinalAmount,
		ShipmentAddress:    updateShipmentAddr,
		PaymentMethod:      updatedOrder.PaymentMethod,
		Note:               updatedOrder.Note,
		Reason:             updatedOrder.Reason,
		CreatedAt:          &updatedOrder.CreatedAt,
		UpdatedAt:          &updatedOrder.UpdatedAt,
		DeletedAt:          updatedOrder.DeletedAt,
	}}, nil
}

func (s *service) SoftDeleteOrder(ctx context.Context, input *dto.SoftDeleteOrderInput, md metadata.RequestMetadata) (*dto.SoftDeleteOrderResponse, error) {
	orderId := input.OrderId
	deletedOrder, err := s.repository.SoftDeleteOrderById(ctx, &dto.SoftDeleteOrderByIdParams{OrderId: orderId})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var deleteShipmentAddr *dto.ShipmentAddressRequest
	if len(deletedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(deletedOrder.ShipmentAddress, &addr); err != nil {
			return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
		}
		deleteShipmentAddr = &addr
	}

	return &dto.SoftDeleteOrderResponse{Order: &dto.OrderResponse{
		OrderId:            deletedOrder.OrderId,
		UserId:             deletedOrder.UserId,
		Status:             deletedOrder.Status,
		OrderType:          deletedOrder.OrderType,
		TotalProductsPrice: deletedOrder.TotalProductsPrice,
		ShipmentFee:        deletedOrder.ShipmentFee,
		VoucherDiscount:    deletedOrder.VoucherDiscount,
		PointDiscount:      deletedOrder.PointDiscount,
		FinalAmount:        deletedOrder.FinalAmount,
		ShipmentAddress:    deleteShipmentAddr,
		PaymentMethod:      deletedOrder.PaymentMethod,
		Note:               deletedOrder.Note,
		Reason:             deletedOrder.Reason,
		CreatedAt:          &deletedOrder.CreatedAt,
		UpdatedAt:          &deletedOrder.UpdatedAt,
		DeletedAt:          deletedOrder.DeletedAt,
	}}, nil
}

func (s *service) RestoreOrder(ctx context.Context, input *dto.RestoreOrderInput, md metadata.RequestMetadata) (*dto.RestoreOrderResponse, error) {
	orderId := input.OrderId
	restoredOrder, err := s.repository.RestoreOrderById(ctx, &dto.RestoreOrderByIdParams{OrderId: orderId})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var restoreShipmentAddr *dto.ShipmentAddressRequest
	if len(restoredOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(restoredOrder.ShipmentAddress, &addr); err != nil {
			return nil, s.grpc.Internal("Dữ liệu địa chỉ giao hàng không hợp lệ")
		}
		restoreShipmentAddr = &addr
	}

	return &dto.RestoreOrderResponse{Order: &dto.OrderResponse{
		OrderId:            restoredOrder.OrderId,
		UserId:             restoredOrder.UserId,
		Status:             restoredOrder.Status,
		OrderType:          restoredOrder.OrderType,
		TotalProductsPrice: restoredOrder.TotalProductsPrice,
		ShipmentFee:        restoredOrder.ShipmentFee,
		VoucherDiscount:    restoredOrder.VoucherDiscount,
		PointDiscount:      restoredOrder.PointDiscount,
		FinalAmount:        restoredOrder.FinalAmount,
		ShipmentAddress:    restoreShipmentAddr,
		PaymentMethod:      restoredOrder.PaymentMethod,
		Note:               restoredOrder.Note,
		Reason:             restoredOrder.Reason,
		CreatedAt:          &restoredOrder.CreatedAt,
		UpdatedAt:          &restoredOrder.UpdatedAt,
		DeletedAt:          restoredOrder.DeletedAt,
	}}, nil
}
