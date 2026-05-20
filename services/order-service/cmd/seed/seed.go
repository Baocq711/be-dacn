package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const serviceName = "ORDER-SERVICE"

type orderSeed struct {
	id                 uuid.UUID
	userID             uuid.UUID
	status             string
	orderType          string
	totalProductsPrice int64
	shipmentFee        int64
	voucherDiscount    int64
	pointDiscount      int64
	finalAmount        int64
	shipmentAddress    string
	paymentMethod      string
	note               *string
	reason             *string
	idempotencyKey     *uuid.UUID
	expiresAt          *time.Time
	createdAt          time.Time
	updatedAt          time.Time
	items              []orderItemSeed
	payment            paymentSeed
	shipment           shipmentSeed
}

type orderItemSeed struct {
	productID       uuid.UUID
	variantID       uuid.UUID
	productName     string
	sku             string
	images          []string
	originalPrice   int64
	appliedDiscount int64
	finalPrice      int64
	quantity        int64
	itemType        string
}

type paymentSeed struct {
	method                 string
	status                 string
	amount                 int64
	paidAt                 *time.Time
	transactionNo          *int64
	bankCode               *string
	cardType               *string
	txnRef                 *string
	vnpayResponseCode      *int64
	vnpayPayDate           *time.Time
	vnpayTransactionStatus *int64
	urlExpiresAt           *time.Time
	createdAt              time.Time
	updatedAt              time.Time
}

type shipmentSeed struct {
	carrier        *string
	trackingNumber *string
	status         string
	shippedAt      *time.Time
	deliveredAt    *time.Time
	createdAt      time.Time
	updatedAt      time.Time
}

var (
	seedNow = time.Now().UTC()

	noteFastDelivery = strPtr("Giao giờ hành chính")
	noteGift         = strPtr("Đóng gói làm quà")
	noteCallBefore   = strPtr("Gọi trước khi giao")
	reasonCancelled  = strPtr("Khách đổi ý trước khi xác nhận")
	reasonReturned   = strPtr("Khách yêu cầu trả hàng do không vừa size")
	reasonRefunded   = strPtr("Hoàn tiền sau khi xác nhận trả hàng")

	carrierGHN  = strPtr("GHN")
	carrierGHTK = strPtr("GHTK")

	paidAt1      = seedNow.Add(-96 * time.Hour)
	paidAt2      = seedNow.Add(-72 * time.Hour)
	paidAt3      = seedNow.Add(-48 * time.Hour)
	paidAt4      = seedNow.Add(-36 * time.Hour)
	shippedAt1   = seedNow.Add(-84 * time.Hour)
	deliveredAt1 = seedNow.Add(-48 * time.Hour)
	shippedAt2   = seedNow.Add(-36 * time.Hour)
	shippedAt3   = seedNow.Add(-18 * time.Hour)
	vnpayExpires = seedNow.Add(30 * time.Minute)
)

func main() {
	start := time.Now()
	pool := seed.ConnectDB()
	defer pool.Close()
	ctx := context.Background()

	seed.TruncateTables(ctx, pool,
		"return_request_items",
		"return_requests",
		"order_relations",
		"order_status_histories",
		"shipments",
		"payments",
		"order_items",
		"orders",
	)

	data := orders()
	orderItemIDsByOrderID := seedOrders(ctx, pool, data)
	seedOrderStatusHistories(ctx, pool, data)
	seedOrderRelations(ctx, pool)
	seedReturnRequests(ctx, pool, orderItemIDsByOrderID)
	printSummary(ctx, pool, start)
}

func seedOrders(ctx context.Context, pool *pgxpool.Pool, orders []orderSeed) map[uuid.UUID][]uuid.UUID {
	log.Println("Seeding orders...")
	orderItemIDsByOrderID := make(map[uuid.UUID][]uuid.UUID, len(orders))
	globalItemIdx := 0
	for orderIdx, order := range orders {
		mustExec(ctx, pool, `
			INSERT INTO orders (
				id,
				user_id,
				status,
				order_type,
				total_products_price,
				shipment_fee,
				voucher_discount,
				point_discount,
				final_amount,
				shipment_address,
				payment_method,
				note,
				reason,
				idempotency_key,
				expires_at,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::JSONB, $11, $12, $13, $14, $15, $16, $17)`,
			order.id,
			order.userID,
			order.status,
			order.orderType,
			order.totalProductsPrice,
			order.shipmentFee,
			order.voucherDiscount,
			order.pointDiscount,
			order.finalAmount,
			order.shipmentAddress,
			order.paymentMethod,
			order.note,
			order.reason,
			nullableUUID(order.idempotencyKey),
			order.expiresAt,
			order.createdAt,
			order.updatedAt,
		)

		itemIDs := make([]uuid.UUID, 0, len(order.items))
		for _, item := range order.items {
			if globalItemIdx >= len(seed.OrderItemIDs) {
				log.Fatalf("order_items count exceeds seed.OrderItemIDs=%d", len(seed.OrderItemIDs))
			}
			itemID := seed.OrderItemIDs[globalItemIdx]
			globalItemIdx++
			itemIDs = append(itemIDs, itemID)
			mustExec(ctx, pool, `
				INSERT INTO order_items (
					id,
					order_id,
					product_id,
					variant_id,
					product_name,
					sku,
					images,
					original_price,
					applied_discount,
					final_price,
					quantity,
					item_type,
					created_at
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7::TEXT[], $8, $9, $10, $11, $12, $13)`,
				itemID,
				order.id,
				item.productID,
				item.variantID,
				item.productName,
				item.sku,
				item.images,
				item.originalPrice,
				item.appliedDiscount,
				item.finalPrice,
				item.quantity,
				item.itemType,
				order.createdAt,
			)
		}
		orderItemIDsByOrderID[order.id] = itemIDs

		mustExec(ctx, pool, `
			INSERT INTO payments (
				id,
				order_id,
				method,
				status,
				amount,
				paid_at,
				transaction_no,
				bank_code,
				card_type,
				txn_ref,
				vnpay_response_code,
				vnpay_pay_date,
				vnpay_transaction_status,
				url_expires_at,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`,
			seed.PaymentIDs[orderIdx],
			order.id,
			order.payment.method,
			order.payment.status,
			order.payment.amount,
			order.payment.paidAt,
			order.payment.transactionNo,
			order.payment.bankCode,
			order.payment.cardType,
			order.payment.txnRef,
			order.payment.vnpayResponseCode,
			order.payment.vnpayPayDate,
			order.payment.vnpayTransactionStatus,
			order.payment.urlExpiresAt,
			order.payment.createdAt,
			order.payment.updatedAt,
		)

		mustExec(ctx, pool, `
			INSERT INTO shipments (
				id,
				order_id,
				carrier,
				tracking_number,
				status,
				shipped_at,
				delivered_at,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			seed.ShipmentIDs[orderIdx],
			order.id,
			order.shipment.carrier,
			order.shipment.trackingNumber,
			order.shipment.status,
			order.shipment.shippedAt,
			order.shipment.deliveredAt,
			order.shipment.createdAt,
			order.shipment.updatedAt,
		)
	}
	return orderItemIDsByOrderID
}

func seedOrderStatusHistories(ctx context.Context, pool *pgxpool.Pool, orders []orderSeed) {
	log.Println("Seeding order status histories...")
	globalIdx := 0
	for _, order := range orders {
		path := statusPath(order.status)
		for index, status := range path {
			if globalIdx >= len(seed.OrderStatusHistoryIDs) {
				log.Fatalf("order_status_histories count exceeds seed.OrderStatusHistoryIDs=%d", len(seed.OrderStatusHistoryIDs))
			}
			histID := seed.OrderStatusHistoryIDs[globalIdx]
			globalIdx++

			var fromStatus any
			if index > 0 {
				fromStatus = path[index-1]
			}

			actorID := seed.UserAdminID
			requestID := (*uuid.UUID)(nil)
			if index == 0 {
				actorID = order.userID
				requestID = order.idempotencyKey
			}

			reason := (*string)(nil)
			if index == len(path)-1 && isReasonStatus(status) {
				reason = order.reason
			}

			mustExec(ctx, pool, `
				INSERT INTO order_status_histories (
					id,
					order_id,
					from_status,
					to_status,
					reason,
					actor_id,
					request_id,
					created_at
				)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				histID,
				order.id,
				fromStatus,
				status,
				reason,
				actorID,
				nullableUUID(requestID),
				order.createdAt.Add(time.Duration(index)*2*time.Hour),
			)
		}
	}
}

func seedOrderRelations(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding order relations...")
	mustExec(ctx, pool, `
		INSERT INTO order_relations (id, source_order_id, target_order_id, type)
		VALUES
			($1, $2, $3, 'return'),
			($4, $5, $6, 'exchange'),
			($7, $8, $9, 'return')`,
		seed.OrderRelationIDs[0], seed.OrderIDs[0], seed.OrderIDs[5],
		seed.OrderRelationIDs[1], seed.OrderIDs[1], seed.OrderIDs[4],
		seed.OrderRelationIDs[2], seed.OrderIDs[2], seed.OrderIDs[12],
	)
}

func orders() []orderSeed {
	addressHoChiMinh := `{"name":"Nguyễn Văn A","phone":"0901234567","province_code":"79","district_code":"760","ward_code":"26734","detail":"123 Nguyễn Huệ, Quận 1"}`
	addressHaNoi := `{"name":"Trần Thị B","phone":"0912345678","province_code":"01","district_code":"001","ward_code":"00001","detail":"12 Lý Thái Tổ, Hoàn Kiếm"}`
	addressDaNang := `{"name":"Lê Văn C","phone":"0987654321","province_code":"48","district_code":"490","ward_code":"20194","detail":"45 Bạch Đằng, Hải Châu"}`

	return []orderSeed{
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[0],
			userID:             seed.UserNormalID,
			status:             "completed",
			orderType:          "standard",
			totalProductsPrice: 34990000,
			shipmentFee:        30000,
			voucherDiscount:    1000000,
			finalAmount:        34020000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "vnpay",
			note:               noteFastDelivery,
			createdAt:          seedNow.Add(-120 * time.Hour),
			updatedAt:          seedNow.Add(-48 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[0], seed.VariantIDs[0], "iPhone 16 Pro Max", "IP16PM-256-TN", 34990000, 0, 34990000, 1, "sale"),
			},
			payment: paymentSeed{
				method:                 "vnpay",
				status:                 "paid",
				amount:                 34020000,
				paidAt:                 &paidAt1,
				transactionNo:          int64Ptr(202604290001),
				bankCode:               strPtr("NCB"),
				cardType:               strPtr("ATM"),
				txnRef:                 strPtr("ORDER-0001"),
				vnpayResponseCode:      int64Ptr(00),
				vnpayPayDate:           &paidAt1,
				vnpayTransactionStatus: int64Ptr(00),
			},
			shipment: shipmentSeed{
				carrier:        carrierGHN,
				trackingNumber: strPtr("GHN000000001"),
				status:         "delivered",
				shippedAt:      &shippedAt1,
				deliveredAt:    &deliveredAt1,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[1],
			userID:             seed.UserNormalID,
			status:             "completed",
			orderType:          "standard",
			totalProductsPrice: 398000,
			shipmentFee:        25000,
			pointDiscount:      20000,
			finalAmount:        403000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "cod",
			note:               noteGift,
			createdAt:          seedNow.Add(-96 * time.Hour),
			updatedAt:          seedNow.Add(-36 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[16], seed.VariantIDs[48], "Áo thun nam basic", "TSHIRT-M-BLACK", 199000, 0, 199000, 2, "sale"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "paid",
				amount: 403000,
				paidAt: &paidAt2,
			},
			shipment: shipmentSeed{
				carrier:        carrierGHTK,
				trackingNumber: strPtr("GHTK000000002"),
				status:         "delivered",
				shippedAt:      &shippedAt1,
				deliveredAt:    &deliveredAt1,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[2],
			userID:             seed.UserModeratorID,
			status:             "completed",
			orderType:          "standard",
			totalProductsPrice: 2299000,
			voucherDiscount:    150000,
			finalAmount:        2149000,
			shipmentAddress:    addressHaNoi,
			paymentMethod:      "bank_transfer",
			createdAt:          seedNow.Add(-84 * time.Hour),
			updatedAt:          seedNow.Add(-30 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[30], seed.VariantIDs[90], "Giày chạy bộ Nike", "NIKE-RUN-42", 2299000, 150000, 2149000, 1, "sale"),
			},
			payment: paymentSeed{
				method:        "bank_transfer",
				status:        "paid",
				amount:        2149000,
				paidAt:        &paidAt3,
				transactionNo: int64Ptr(202604290003),
			},
			shipment: shipmentSeed{
				carrier:        carrierGHN,
				trackingNumber: strPtr("GHN000000003"),
				status:         "delivered",
				shippedAt:      &shippedAt1,
				deliveredAt:    &deliveredAt1,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[3],
			userID:             seed.UserAdminID,
			status:             "completed",
			orderType:          "standard",
			totalProductsPrice: 1299000,
			shipmentFee:        25000,
			finalAmount:        1324000,
			shipmentAddress:    addressHaNoi,
			paymentMethod:      "cod",
			note:               noteCallBefore,
			createdAt:          seedNow.Add(-72 * time.Hour),
			updatedAt:          seedNow.Add(-24 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[41], seed.VariantIDs[123], "Tai nghe Bluetooth", "HEADPHONE-BT-BLACK", 1299000, 0, 1299000, 1, "sale"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "paid",
				amount: 1324000,
				paidAt: &paidAt4,
			},
			shipment: shipmentSeed{
				carrier:        carrierGHTK,
				trackingNumber: strPtr("GHTK000000004"),
				status:         "delivered",
				shippedAt:      &shippedAt2,
				deliveredAt:    &deliveredAt1,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[4],
			userID:             seed.UserNormalID,
			status:             "delivering",
			orderType:          "exchange",
			totalProductsPrice: 299000,
			shipmentFee:        25000,
			finalAmount:        324000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "cod",
			reason:             strPtr("Đổi size áo"),
			createdAt:          seedNow.Add(-60 * time.Hour),
			updatedAt:          seedNow.Add(-12 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[17], seed.VariantIDs[51], "Áo polo nam", "POLO-M-NAVY", 299000, 0, 299000, 1, "exchange"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "pending",
				amount: 324000,
			},
			shipment: shipmentSeed{
				carrier:        carrierGHN,
				trackingNumber: strPtr("GHN000000005"),
				status:         "in_transit",
				shippedAt:      &shippedAt2,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[5],
			userID:             seed.UserNormalID,
			status:             "returned",
			orderType:          "return",
			totalProductsPrice: 199000,
			finalAmount:        199000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "cod",
			reason:             reasonReturned,
			createdAt:          seedNow.Add(-54 * time.Hour),
			updatedAt:          seedNow.Add(-6 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[16], seed.VariantIDs[49], "Áo thun nam basic", "TSHIRT-L-WHITE", 199000, 0, 199000, 1, "return"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "refunded",
				amount: 199000,
			},
			shipment: shipmentSeed{
				carrier:        carrierGHTK,
				trackingNumber: strPtr("GHTK000000006"),
				status:         "returned",
				shippedAt:      &shippedAt2,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[6],
			userID:             seed.UserModeratorID,
			status:             "confirmed",
			orderType:          "standard",
			totalProductsPrice: 599000,
			shipmentFee:        25000,
			finalAmount:        624000,
			shipmentAddress:    addressDaNang,
			paymentMethod:      "vnpay",
			note:               noteCallBefore,
			createdAt:          seedNow.Add(-30 * time.Hour),
			updatedAt:          seedNow.Add(-28 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[23], seed.VariantIDs[69], "Đầm nữ midi", "DRESS-M-BEIGE", 599000, 0, 599000, 1, "sale"),
			},
			payment: paymentSeed{
				method:                 "vnpay",
				status:                 "paid",
				amount:                 624000,
				paidAt:                 &paidAt4,
				transactionNo:          int64Ptr(202604290006),
				bankCode:               strPtr("NCB"),
				cardType:               strPtr("ATM"),
				txnRef:                 strPtr("ORDER-0006"),
				vnpayResponseCode:      int64Ptr(00),
				vnpayPayDate:           &paidAt4,
				vnpayTransactionStatus: int64Ptr(00),
			},
			shipment: shipmentSeed{
				status: "pending",
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[7],
			userID:             seed.UserNormalID,
			status:             "handed_to_carrier",
			orderType:          "standard",
			totalProductsPrice: 1299000,
			shipmentFee:        25000,
			finalAmount:        1324000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "cod",
			createdAt:          seedNow.Add(-24 * time.Hour),
			updatedAt:          seedNow.Add(-8 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[41], seed.VariantIDs[123], "Tai nghe Bluetooth", "HEADPHONE-BT-BLACK", 1299000, 0, 1299000, 1, "sale"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "pending",
				amount: 1324000,
			},
			shipment: shipmentSeed{
				carrier:        carrierGHN,
				trackingNumber: strPtr("GHN000000007"),
				status:         "shipped",
				shippedAt:      &shippedAt3,
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[8],
			userID:             seed.UserModeratorID,
			status:             "packing",
			orderType:          "standard",
			totalProductsPrice: 699000,
			shipmentFee:        25000,
			finalAmount:        724000,
			shipmentAddress:    addressHaNoi,
			paymentMethod:      "cod",
			createdAt:          seedNow.Add(-18 * time.Hour),
			updatedAt:          seedNow.Add(-10 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[36], seed.VariantIDs[108], "Balo laptop", "BALO-25L-BLACK", 699000, 0, 699000, 1, "sale"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "pending",
				amount: 724000,
			},
			shipment: shipmentSeed{
				status: "pending",
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[9],
			userID:             seed.UserAdminID,
			status:             "pending",
			orderType:          "standard",
			totalProductsPrice: 1799000,
			shipmentFee:        30000,
			voucherDiscount:    100000,
			finalAmount:        1729000,
			shipmentAddress:    addressHaNoi,
			paymentMethod:      "cod",
			note:               noteFastDelivery,
			createdAt:          seedNow.Add(-8 * time.Hour),
			updatedAt:          seedNow.Add(-8 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[48], seed.VariantIDs[144], "Nồi chiên không dầu", "AIRFRYER-6L", 1799000, 100000, 1699000, 1, "sale"),
			},
			payment: paymentSeed{
				method: "cod",
				status: "pending",
				amount: 1729000,
			},
			shipment: shipmentSeed{
				status: "pending",
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[10],
			userID:             seed.UserNormalID,
			status:             "pending",
			orderType:          "standard",
			totalProductsPrice: 398000,
			shipmentFee:        25000,
			finalAmount:        423000,
			shipmentAddress:    addressHoChiMinh,
			paymentMethod:      "vnpay",
			note:               noteCallBefore,
			expiresAt:          &vnpayExpires,
			createdAt:          seedNow.Add(-20 * time.Minute),
			updatedAt:          seedNow.Add(-20 * time.Minute),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[16], seed.VariantIDs[48], "Áo thun nam basic", "TSHIRT-M-BLACK", 199000, 0, 199000, 2, "sale"),
			},
			payment: paymentSeed{
				method:       "vnpay",
				status:       "pending",
				amount:       423000,
				txnRef:       strPtr("ORDER-0010"),
				urlExpiresAt: &vnpayExpires,
			},
			shipment: shipmentSeed{
				status: "pending",
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[11],
			userID:             seed.UserAdminID,
			status:             "cancelled",
			orderType:          "standard",
			totalProductsPrice: 699000,
			shipmentFee:        25000,
			finalAmount:        724000,
			shipmentAddress:    addressHaNoi,
			paymentMethod:      "e_wallet",
			reason:             reasonCancelled,
			createdAt:          seedNow.Add(-12 * time.Hour),
			updatedAt:          seedNow.Add(-11 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[36], seed.VariantIDs[108], "Balo laptop", "BALO-25L-BLACK", 699000, 0, 699000, 1, "sale"),
			},
			payment: paymentSeed{
				method: "e_wallet",
				status: "failed",
				amount: 724000,
			},
			shipment: shipmentSeed{
				status: "pending",
			},
		}),
		newOrderSeed(orderSeed{
			id:                 seed.OrderIDs[12],
			userID:             seed.UserModeratorID,
			status:             "refunded",
			orderType:          "return",
			totalProductsPrice: 2299000,
			finalAmount:        2299000,
			shipmentAddress:    addressDaNang,
			paymentMethod:      "bank_transfer",
			reason:             reasonRefunded,
			createdAt:          seedNow.Add(-48 * time.Hour),
			updatedAt:          seedNow.Add(-3 * time.Hour),
			items: []orderItemSeed{
				newOrderItemSeed(seed.ProductIDs[30], seed.VariantIDs[90], "Giày chạy bộ Nike", "NIKE-RUN-42", 2299000, 0, 2299000, 1, "return"),
			},
			payment: paymentSeed{
				method:        "bank_transfer",
				status:        "refunded",
				amount:        2299000,
				paidAt:        &paidAt3,
				transactionNo: int64Ptr(202604290012),
			},
			shipment: shipmentSeed{
				carrier:        carrierGHN,
				trackingNumber: strPtr("GHN000000012"),
				status:         "returned",
				shippedAt:      &shippedAt2,
			},
		}),
	}
}

func newOrderSeed(order orderSeed) orderSeed {
	if order.idempotencyKey == nil {
		for i, oid := range seed.OrderIDs {
			if oid == order.id {
				key := seed.OrderIdempotencyKeys[i]
				order.idempotencyKey = &key
				break
			}
		}
	}
	if order.updatedAt.IsZero() {
		order.updatedAt = order.createdAt
	}
	if order.payment.createdAt.IsZero() {
		order.payment.createdAt = order.createdAt
	}
	if order.payment.updatedAt.IsZero() {
		order.payment.updatedAt = order.updatedAt
	}
	if order.shipment.createdAt.IsZero() {
		order.shipment.createdAt = order.createdAt
	}
	if order.shipment.updatedAt.IsZero() {
		order.shipment.updatedAt = order.updatedAt
	}

	return order
}

func newOrderItemSeed(
	productID uuid.UUID,
	variantID uuid.UUID,
	productName string,
	sku string,
	originalPrice int64,
	appliedDiscount int64,
	finalPrice int64,
	quantity int64,
	itemType string,
) orderItemSeed {
	return orderItemSeed{
		productID:       productID,
		variantID:       variantID,
		productName:     productName,
		sku:             sku,
		images:          []string{imageURL(productName)},
		originalPrice:   originalPrice,
		appliedDiscount: appliedDiscount,
		finalPrice:      finalPrice,
		quantity:        quantity,
		itemType:        itemType,
	}
}

func statusPath(status string) []string {
	switch status {
	case "pending":
		return []string{"pending"}
	case "confirmed":
		return []string{"pending", "confirmed"}
	case "packing":
		return []string{"pending", "confirmed", "packing"}
	case "handed_to_carrier":
		return []string{"pending", "confirmed", "packing", "handed_to_carrier"}
	case "delivering":
		return []string{"pending", "confirmed", "packing", "handed_to_carrier", "delivering"}
	case "completed":
		return []string{"pending", "confirmed", "packing", "handed_to_carrier", "delivering", "completed"}
	case "cancelled":
		return []string{"pending", "cancelled"}
	case "returned":
		return []string{"pending", "confirmed", "packing", "handed_to_carrier", "delivering", "completed", "returned"}
	case "refunded":
		return []string{"pending", "confirmed", "packing", "handed_to_carrier", "delivering", "completed", "returned", "refunded"}
	default:
		log.Fatalf("unknown order status %q", status)
	}

	return nil
}

func isReasonStatus(status string) bool {
	return status == "cancelled" || status == "returned" || status == "refunded"
}

func printSummary(ctx context.Context, pool *pgxpool.Pool, start time.Time) {
	tables := []string{
		"orders",
		"order_items",
		"payments",
		"shipments",
		"order_status_histories",
		"order_relations",
		"return_requests",
		"return_request_items",
	}

	log.Println("═══════════════════════════════════════════")
	log.Printf("       %s SEED COMPLETE", serviceName)
	log.Println("═══════════════════════════════════════════")
	for _, table := range tables {
		var count int
		if err := pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count); err != nil {
			log.Fatalf("count table %s failed: %v", table, err)
		}
		log.Printf("%-26s %d", table+":", count)
	}
	log.Printf("Seed took: %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}

func imageURL(text string) string {
	return fmt.Sprintf("https://placehold.co/800x1000/png?text=%s", url.QueryEscape(text))
}

func vnpayPayDate(value time.Time) string {
	return value.Format("20060102150405")
}

func seedReturnRequests(ctx context.Context, pool *pgxpool.Pool, orderItemIDsByOrderID map[uuid.UUID][]uuid.UUID) {
	log.Println("Seeding return requests...")

	type returnRequest struct {
		id           uuid.UUID
		orderID      uuid.UUID
		userID       uuid.UUID
		status       string
		reasonCode   string
		reasonText   string
		adminNote    *string
		refundMethod string
		refundAmount int64
		createdAt    time.Time
		itemIDs      []uuid.UUID
		quantity     int64
		condition    string
	}

	approvedNote := strPtr("Đã duyệt yêu cầu, vui lòng gửi hàng về kho")
	refundedNote := strPtr("Đã hoàn tiền vào tài khoản gốc")

	requests := []returnRequest{
		{
			id:           seed.ReturnRequestIDs[0],
			orderID:      seed.OrderIDs[0],
			userID:       seed.UserNormalID,
			status:       "refunded",
			reasonCode:   "wrong_size",
			reasonText:   "Áo to hơn size đặt, muốn hoàn tiền",
			adminNote:    refundedNote,
			refundMethod: "original",
			refundAmount: 199000,
			createdAt:    seedNow.Add(-60 * time.Hour),
			itemIDs:      orderItemIDsByOrderID[seed.OrderIDs[0]],
			quantity:     1,
			condition:    "new",
		},
		{
			id:           seed.ReturnRequestIDs[1],
			orderID:      seed.OrderIDs[2],
			userID:       seed.UserModeratorID,
			status:       "approved",
			reasonCode:   "defective",
			reasonText:   "Giày bị bong keo sau khi mở hộp",
			adminNote:    approvedNote,
			refundMethod: "loyalty",
			refundAmount: 2149000,
			createdAt:    seedNow.Add(-20 * time.Hour),
			itemIDs:      orderItemIDsByOrderID[seed.OrderIDs[2]],
			quantity:     1,
			condition:    "damaged",
		},
		{
			id:           seed.ReturnRequestIDs[2],
			orderID:      seed.OrderIDs[3],
			userID:       seed.UserAdminID,
			status:       "pending_approval",
			reasonCode:   "changed_mind",
			reasonText:   "Đổi ý không muốn dùng nữa",
			adminNote:    nil,
			refundMethod: "original",
			refundAmount: 1299000,
			createdAt:    seedNow.Add(-2 * time.Hour),
			itemIDs:      orderItemIDsByOrderID[seed.OrderIDs[3]],
			quantity:     1,
			condition:    "new",
		},
	}

	itemGlobalIdx := 0
	for _, req := range requests {
		mustExec(ctx, pool, `
			INSERT INTO return_requests (
				id,
				order_id,
				user_id,
				status,
				reason_code,
				reason_text,
				photos,
				admin_note,
				refund_method,
				refund_amount,
				created_at,
				updated_at
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7::TEXT[], $8, $9, $10, $11, $12)`,
			req.id,
			req.orderID,
			req.userID,
			req.status,
			req.reasonCode,
			req.reasonText,
			[]string{},
			req.adminNote,
			req.refundMethod,
			req.refundAmount,
			req.createdAt,
			req.createdAt,
		)

		if len(req.itemIDs) == 0 {
			log.Fatalf("no order_items found for order %s when seeding return request", req.orderID)
		}

		if itemGlobalIdx >= len(seed.ReturnRequestItemIDs) {
			log.Fatalf("return_request_items count exceeds seed.ReturnRequestItemIDs=%d", len(seed.ReturnRequestItemIDs))
		}
		itemID := seed.ReturnRequestItemIDs[itemGlobalIdx]
		itemGlobalIdx++

		mustExec(ctx, pool, `
			INSERT INTO return_request_items (
				id,
				return_request_id,
				order_item_id,
				quantity,
				item_condition,
				created_at
			)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			itemID,
			req.id,
			req.itemIDs[0],
			req.quantity,
			req.condition,
			req.createdAt,
		)
	}
	log.Printf("Seeded %d return_requests", len(requests))
}

//go:fix inline
func strPtr(value string) *string {
	return new(value)
}

func int64Ptr(value int64) *int64 {
	return new(value)
}

//go:fix inline
func uuidPtr(value uuid.UUID) *uuid.UUID {
	return new(value)
}

func nullableUUID(value *uuid.UUID) any {
	if value == nil {
		return nil
	}

	return *value
}

func mustExec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) {
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		log.Fatalf("seed exec failed: %v\nSQL: %s", err, sql)
	}
}
