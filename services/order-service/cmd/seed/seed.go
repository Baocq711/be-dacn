package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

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
	method            string
	status            string
	amount            int64
	paidAt            *time.Time
	transactionNo     *string
	bankCode          *string
	cardType          *string
	txnRef            *string
	vnpayResponseCode *string
}

type shipmentSeed struct {
	carrier        *string
	trackingNumber *string
	status         string
	shippedAt      *time.Time
	deliveredAt    *time.Time
}

var (
	noteFastDelivery = strPtr("Giao giờ hành chính")
	noteGift         = strPtr("Đóng gói làm quà")
	reasonCancelled  = strPtr("Khách đổi ý trước khi xác nhận")
	reasonReturned   = strPtr("Khách yêu cầu trả hàng do không vừa size")

	carrierGHN  = strPtr("GHN")
	carrierGHTK = strPtr("GHTK")

	paidAt1      = time.Now().Add(-96 * time.Hour)
	paidAt2      = time.Now().Add(-72 * time.Hour)
	paidAt3      = time.Now().Add(-48 * time.Hour)
	shippedAt1   = time.Now().Add(-84 * time.Hour)
	deliveredAt1 = time.Now().Add(-48 * time.Hour)
	shippedAt2   = time.Now().Add(-36 * time.Hour)
)

func main() {
	start := time.Now()
	pool := seed.ConnectDB()
	defer pool.Close()
	ctx := context.Background()

	seed.TruncateTables(ctx, pool,
		"order_relations",
		"shipments",
		"payments",
		"order_items",
		"orders",
	)

	seedOrders(ctx, pool)
	seedOrderRelations(ctx, pool)
	printSummary(ctx, pool, start)
}

func seedOrders(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding orders...")
	for _, order := range orders() {
		mustExec(ctx, pool, `
			INSERT INTO orders (
				id, user_id, status, order_type, total_products_price, shipment_fee,
				voucher_discount, point_discount, final_amount, shipment_address,
				payment_method, note, reason
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10::JSONB, $11, $12, $13)`,
			order.id, order.userID, order.status, order.orderType, order.totalProductsPrice,
			order.shipmentFee, order.voucherDiscount, order.pointDiscount, order.finalAmount,
			order.shipmentAddress, order.paymentMethod, order.note, order.reason,
		)

		for _, item := range order.items {
			mustExec(ctx, pool, `
				INSERT INTO order_items (
					order_id, product_id, variant_id, product_name, sku, images,
					original_price, applied_discount, final_price, quantity, item_type
				)
				VALUES ($1, $2, $3, $4, $5, $6::TEXT[], $7, $8, $9, $10, $11)`,
				order.id, item.productID, item.variantID, item.productName, item.sku, item.images,
				item.originalPrice, item.appliedDiscount, item.finalPrice, item.quantity, item.itemType,
			)
		}

		mustExec(ctx, pool, `
			INSERT INTO payments (
				order_id, method, status, amount, paid_at, transaction_no,
				bank_code, card_type, txn_ref, vnpay_response_code
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			order.id, order.payment.method, order.payment.status, order.payment.amount, order.payment.paidAt,
			order.payment.transactionNo, order.payment.bankCode, order.payment.cardType,
			order.payment.txnRef, order.payment.vnpayResponseCode,
		)

		mustExec(ctx, pool, `
			INSERT INTO shipments (
				order_id, carrier, tracking_number, status, shipped_at, delivered_at
			)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			order.id, order.shipment.carrier, order.shipment.trackingNumber,
			order.shipment.status, order.shipment.shippedAt, order.shipment.deliveredAt,
		)
	}
}

func seedOrderRelations(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding order relations...")
	mustExec(ctx, pool, `
		INSERT INTO order_relations (source_order_id, target_order_id, type)
		VALUES
			($1, $2, 'RETURN'),
			($3, $4, 'EXCHANGE')`,
		seed.OrderIDs[0], seed.OrderIDs[5],
		seed.OrderIDs[1], seed.OrderIDs[4],
	)
}

func orders() []orderSeed {
	address := `{"name":"Nguyễn Văn A","phone":"0901234567","province_code":"79","district_code":"760","ward_code":"26734","detail":"123 Nguyễn Huệ, Quận 1"}`
	address2 := `{"name":"Trần Thị B","phone":"0912345678","province_code":"01","district_code":"001","ward_code":"00001","detail":"12 Lý Thái Tổ, Hoàn Kiếm"}`

	return []orderSeed{
		{
			id: seed.OrderIDs[0], userID: seed.UserNormalID, status: "COMPLETED", orderType: "STANDARD",
			totalProductsPrice: 34990000, shipmentFee: 30000, voucherDiscount: 1000000, pointDiscount: 0, finalAmount: 34020000,
			shipmentAddress: address, paymentMethod: "VNPAY", note: noteFastDelivery,
			items:    []orderItemSeed{{seed.ProductIDs[0], seed.VariantIDs[0], "iPhone 16 Pro Max", "IP16PM-256-TN", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/ip16pm-256-tn.jpg"}, 34990000, 0, 34990000, 1, "SALE"}},
			payment:  paymentSeed{method: "VNPAY", status: "PAID", amount: 34020000, paidAt: &paidAt1, transactionNo: strPtr("VNP202604290001"), bankCode: strPtr("NCB"), cardType: strPtr("ATM"), txnRef: strPtr("ORDER-0001"), vnpayResponseCode: strPtr("00")},
			shipment: shipmentSeed{carrier: carrierGHN, trackingNumber: strPtr("GHN000000001"), status: "DELIVERED", shippedAt: &shippedAt1, deliveredAt: &deliveredAt1},
		},
		{
			id: seed.OrderIDs[1], userID: seed.UserNormalID, status: "COMPLETED", orderType: "STANDARD",
			totalProductsPrice: 398000, shipmentFee: 25000, voucherDiscount: 0, pointDiscount: 20000, finalAmount: 403000,
			shipmentAddress: address, paymentMethod: "COD", note: noteGift,
			items:    []orderItemSeed{{seed.ProductIDs[16], seed.VariantIDs[48], "Áo thun nam basic", "TSHIRT-M-BLACK", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/tshirt-m-black.jpg"}, 199000, 0, 199000, 2, "SALE"}},
			payment:  paymentSeed{method: "COD", status: "PAID", amount: 403000, paidAt: &paidAt2},
			shipment: shipmentSeed{carrier: carrierGHTK, trackingNumber: strPtr("GHTK000000002"), status: "DELIVERED", shippedAt: &shippedAt1, deliveredAt: &deliveredAt1},
		},
		{
			id: seed.OrderIDs[2], userID: seed.UserModeratorID, status: "COMPLETED", orderType: "STANDARD",
			totalProductsPrice: 2299000, shipmentFee: 0, voucherDiscount: 150000, pointDiscount: 0, finalAmount: 2149000,
			shipmentAddress: address2, paymentMethod: "BANK_TRANSFER",
			items:    []orderItemSeed{{seed.ProductIDs[30], seed.VariantIDs[90], "Giày chạy bộ Nike", "NIKE-RUN-42", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/nike-run-42.jpg"}, 2299000, 150000, 2149000, 1, "SALE"}},
			payment:  paymentSeed{method: "BANK_TRANSFER", status: "PAID", amount: 2149000, paidAt: &paidAt3, transactionNo: strPtr("BANK202604290003")},
			shipment: shipmentSeed{carrier: carrierGHN, trackingNumber: strPtr("GHN000000003"), status: "DELIVERED", shippedAt: &shippedAt1, deliveredAt: &deliveredAt1},
		},
		{
			id: seed.OrderIDs[4], userID: seed.UserNormalID, status: "DELIVERING", orderType: "EXCHANGE",
			totalProductsPrice: 299000, shipmentFee: 25000, voucherDiscount: 0, pointDiscount: 0, finalAmount: 324000,
			shipmentAddress: address, paymentMethod: "COD", reason: strPtr("Đổi size áo"),
			items:    []orderItemSeed{{seed.ProductIDs[17], seed.VariantIDs[51], "Áo polo nam", "POLO-M-NAVY", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/polo-m-navy.jpg"}, 299000, 0, 299000, 1, "EXCHANGE"}},
			payment:  paymentSeed{method: "COD", status: "PENDING", amount: 324000},
			shipment: shipmentSeed{carrier: carrierGHN, trackingNumber: strPtr("GHN000000004"), status: "IN_TRANSIT", shippedAt: &shippedAt2},
		},
		{
			id: seed.OrderIDs[5], userID: seed.UserNormalID, status: "RETURNED", orderType: "RETURN",
			totalProductsPrice: 199000, shipmentFee: 0, voucherDiscount: 0, pointDiscount: 0, finalAmount: 199000,
			shipmentAddress: address, paymentMethod: "COD", reason: reasonReturned,
			items:    []orderItemSeed{{seed.ProductIDs[16], seed.VariantIDs[49], "Áo thun nam basic", "TSHIRT-L-WHITE", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/tshirt-l-white.jpg"}, 199000, 0, 199000, 1, "RETURN"}},
			payment:  paymentSeed{method: "COD", status: "REFUNDED", amount: 199000},
			shipment: shipmentSeed{carrier: carrierGHTK, trackingNumber: strPtr("GHTK000000005"), status: "RETURNED", shippedAt: &shippedAt2},
		},
		{
			id: seed.OrderIDs[9], userID: seed.UserAdminID, status: "PENDING", orderType: "STANDARD",
			totalProductsPrice: 1799000, shipmentFee: 30000, voucherDiscount: 100000, pointDiscount: 0, finalAmount: 1729000,
			shipmentAddress: address2, paymentMethod: "COD", note: noteFastDelivery,
			items:    []orderItemSeed{{seed.ProductIDs[48], seed.VariantIDs[144], "Nồi chiên không dầu", "AIRFRYER-6L", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/airfryer-6l.jpg"}, 1799000, 100000, 1699000, 1, "SALE"}},
			payment:  paymentSeed{method: "COD", status: "PENDING", amount: 1729000},
			shipment: shipmentSeed{status: "PENDING"},
		},
		{
			id: seed.OrderIDs[11], userID: seed.UserAdminID, status: "CANCELLED", orderType: "STANDARD",
			totalProductsPrice: 699000, shipmentFee: 25000, voucherDiscount: 0, pointDiscount: 0, finalAmount: 724000,
			shipmentAddress: address2, paymentMethod: "E_WALLET", reason: reasonCancelled,
			items:    []orderItemSeed{{seed.ProductIDs[36], seed.VariantIDs[108], "Balo laptop", "BALO-25L-BLACK", []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/balo-25l-black.jpg"}, 699000, 0, 699000, 1, "SALE"}},
			payment:  paymentSeed{method: "E_WALLET", status: "FAILED", amount: 724000},
			shipment: shipmentSeed{status: "PENDING"},
		},
	}
}

func printSummary(ctx context.Context, pool *pgxpool.Pool, start time.Time) {
	tables := []string{"orders", "order_items", "payments", "shipments", "order_relations"}
	log.Println("═══════════════════════════════════════════")
	log.Println("       ORDER-SERVICE SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	for _, table := range tables {
		var count int
		pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		log.Printf("%-18s %d", table+":", count)
	}
	log.Printf("Seed took: %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}

func mustExec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) {
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		log.Fatalf("seed exec failed: %v\nSQL: %s", err, sql)
	}
}

func strPtr(s string) *string { return &s }
