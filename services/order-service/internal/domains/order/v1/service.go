package v1

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/Baocq711/be-dacn/order-service/generated/sqlc"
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
	OrderRepository    Repository
	PaymentRepository  PaymentRepository
	ShipmentRepository ShipmentRepository
	ProductClient      productV1.Client
	Tx                 db.TxManager
	Grpc               *grpc.Error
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
	var shipmentAddress []byte
	if input.ShipmentAddress != nil {
		shipmentAddress, _ = json.Marshal(input.ShipmentAddress)
	}

	variantIdSet := map[uuid.UUID]struct{}{}
	for _, item := range input.OrderItems {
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
	for _, item := range input.OrderItems {
		variant, ok := variantMap[item.VariantId]
		if !ok {
			return nil, s.grpc.NotFound("Biến thể sản phẩm không tồn tại")
		}
		totalProductsPrice += variant.Price * item.Quantity
	}

	finalAmount := totalProductsPrice
	var orderResult *dto.CreateOrderResult
	orderItemResults := make([]*dto.CreateOrderItemResult, 0, len(input.OrderItems))

	err = s.tx.ExecTx(ctx, func(q sqlc.Querier) error {
		orderRepository := NewRepository(q, &dto.RepositoryMapperImpl{})
		paymentRepository := paymentV1.NewRepository(q, &paymentDtoV1.RepositoryMapperImpl{})
		shipmentRepository := shipmentV1.NewRepository(q, &shipmentDtoV1.RepositoryMapperImpl{})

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

		for _, item := range input.OrderItems {
			variant := variantMap[item.VariantId]
			createdItem, err := orderRepository.CreateOrderItem(ctx, &dto.CreateOrderItemParams{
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
			if err != nil {
				return err
			}

			orderItemResults = append(orderItemResults, createdItem)
		}

		_, err = paymentRepository.CreatePayment(ctx, &paymentDtoV1.CreatePaymentParams{
			OrderId: orderResult.OrderId,
			Method:  input.PaymentMethod,
			Status:  paymentEnumV1.PaymentStatusPENDING,
			Amount:  finalAmount,
		})
		if err != nil {
			return err
		}

		_, err = shipmentRepository.CreateShipment(ctx, &shipmentDtoV1.CreateShipmentParams{
			OrderId: orderResult.OrderId,
			Status:  shipmentEnumV1.ShipmentStatus_PENDING,
		})
		return err
	})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi tạo đơn hàng")
	}

	var orderShipmentAddr *dto.ShipmentAddressRequest
	if len(orderResult.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(orderResult.ShipmentAddress, &addr); err == nil {
			orderShipmentAddr = &addr
		}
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
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	includeDeleted := input.IncludeDeleted != nil && *input.IncludeDeleted
	var order *dto.OrderResponse

	if md.UserId == uuid.Nil || includeDeleted {
		result, err := s.orderRepository.GetOrderById(ctx, &dto.GetOrderByIdParams{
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
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err == nil {
				shipmentAddr = &addr
			}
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
		result, err := s.orderRepository.GetOrderByIdAndUserId(ctx, &dto.GetOrderByIdAndUserIdParams{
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
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err == nil {
				shipmentAddr = &addr
			}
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

	items, err := s.orderRepository.GetOrderItemsByOrderId(ctx, &dto.GetOrderItemsByOrderIdParams{OrderId: orderId})
	if err != nil {
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy sản phẩm trong đơn hàng")
	}

	payment, err := s.paymentRepository.GetPaymentByOrderId(ctx, &paymentDtoV1.GetPaymentByOrderIdParams{OrderId: orderId})
	if err != nil {
		if errors.Is(err, paymentV1.ErrPaymentNotFound) {
			return nil, s.grpc.NotFound("Thanh toán của đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi khi lấy thanh toán của đơn hàng")
	}

	shipment, err := s.shipmentRepository.GetShipmentByOrderId(ctx, &shipmentDtoV1.GetShipmentByOrderIdParams{OrderId: orderId})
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
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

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
	if md.UserId == uuid.Nil {
		return nil, s.grpc.Unauthenticated("Bạn cần đăng nhập để xem đơn hàng")
	}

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

	orderResponses := make([]*dto.OrderResponse, 0, len(orders))
	for _, result := range orders {
		if result == nil {
			continue
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err == nil {
				shipmentAddr = &addr
			}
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
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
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
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var cancelShipmentAddr *dto.ShipmentAddressRequest
	if len(updatedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(updatedOrder.ShipmentAddress, &addr); err == nil {
			cancelShipmentAddr = &addr
		}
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

	orderResponses := make([]*dto.OrderResponse, 0, len(orders))
	for _, result := range orders {
		if result == nil {
			continue
		}
		var shipmentAddr *dto.ShipmentAddressRequest
		if len(result.ShipmentAddress) > 0 {
			var addr dto.ShipmentAddressRequest
			if err := json.Unmarshal(result.ShipmentAddress, &addr); err == nil {
				shipmentAddr = &addr
			}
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
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var updateShipmentAddr *dto.ShipmentAddressRequest
	if len(updatedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(updatedOrder.ShipmentAddress, &addr); err == nil {
			updateShipmentAddr = &addr
		}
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
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	deletedOrder, err := s.orderRepository.SoftDeleteOrderById(ctx, &dto.SoftDeleteOrderByIdParams{OrderId: orderId})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var deleteShipmentAddr *dto.ShipmentAddressRequest
	if len(deletedOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(deletedOrder.ShipmentAddress, &addr); err == nil {
			deleteShipmentAddr = &addr
		}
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
	if orderId == uuid.Nil {
		return nil, s.grpc.InvalidArgument("OrderId không hợp lệ")
	}

	restoredOrder, err := s.orderRepository.RestoreOrderById(ctx, &dto.RestoreOrderByIdParams{OrderId: orderId})
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			return nil, s.grpc.NotFound("Đơn hàng không tồn tại")
		}
		return nil, s.grpc.MapDBToGRPC(err, "Lỗi xử lý đơn hàng")
	}

	var restoreShipmentAddr *dto.ShipmentAddressRequest
	if len(restoredOrder.ShipmentAddress) > 0 {
		var addr dto.ShipmentAddressRequest
		if err := json.Unmarshal(restoredOrder.ShipmentAddress, &addr); err == nil {
			restoreShipmentAddr = &addr
		}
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
