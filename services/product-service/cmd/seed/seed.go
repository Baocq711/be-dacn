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

type categorySeed struct {
	id       uuid.UUID
	name     string
	slug     string
	path     string
	level    int
	isActive bool
}

type tagSeed struct {
	id          uuid.UUID
	name        string
	slug        string
	description string
	icon        string
	color       string
	isActive    bool
}

type productSeed struct {
	id          uuid.UUID
	categoryID  uuid.UUID
	name        string
	slug        string
	description string
	basePrice   int64
	images      []string
	attributes  string
	isActive    bool
	tagIDs      []uuid.UUID
}

type variantSeed struct {
	id                uuid.UUID
	productID         uuid.UUID
	sku               string
	name              string
	price             int64
	images            []string
	attributes        string
	stock             int64
	reservedStock     int64
	lowStockThreshold int64
	allowPreOrder     bool
}

var categories = []categorySeed{
	{seed.CatElectronicsID, "Điện tử", "dien-tu", "dien_tu", 1, true},
	{seed.CatPhonesID, "Điện thoại", "dien-thoai", "dien_tu.dien_thoai", 2, true},
	{seed.CatLaptopsID, "Laptop", "laptop", "dien_tu.laptop", 2, true},
	{seed.CatTabletsID, "Máy tính bảng", "may-tinh-bang", "dien_tu.may_tinh_bang", 2, true},
	{seed.CatClothingID, "Thời trang", "thoi-trang", "thoi_trang", 1, true},
	{seed.CatMenID, "Thời trang nam", "thoi-trang-nam", "thoi_trang.nam", 2, true},
	{seed.CatWomenID, "Thời trang nữ", "thoi-trang-nu", "thoi_trang.nu", 2, true},
	{seed.CatShoesID, "Giày dép", "giay-dep", "thoi_trang.giay_dep", 2, true},
	{seed.CatAccessoriesID, "Phụ kiện", "phu-kien", "phu_kien", 1, true},
	{seed.CatHomeID, "Nhà cửa", "nha-cua", "nha_cua", 1, true},
}

var tags = []tagSeed{
	{seed.TagNewArrivalID, "Hàng mới", "hang-moi", "Sản phẩm vừa được mở bán", "sparkles", "#0ea5e9", true},
	{seed.TagBestSellerID, "Bán chạy", "ban-chay", "Sản phẩm được mua nhiều", "flame", "#f97316", true},
	{seed.TagSaleID, "Đang giảm giá", "dang-giam-gia", "Sản phẩm đang có ưu đãi", "tag", "#ef4444", true},
	{seed.TagLimitedID, "Giới hạn", "gioi-han", "Phiên bản số lượng giới hạn", "clock", "#8b5cf6", true},
	{seed.TagEcoFriendlyID, "Thân thiện môi trường", "than-thien-moi-truong", "Chất liệu hoặc đóng gói thân thiện môi trường", "leaf", "#22c55e", true},
	{seed.TagPremiumID, "Cao cấp", "cao-cap", "Dòng sản phẩm cao cấp", "gem", "#eab308", true},
	{seed.TagTrendingID, "Xu hướng", "xu-huong", "Đang được quan tâm", "trending-up", "#ec4899", true},
	{seed.TagGiftIdeaID, "Gợi ý quà tặng", "goi-y-qua-tang", "Phù hợp làm quà", "gift", "#14b8a6", true},
	{seed.TagClearanceID, "Xả kho", "xa-kho", "Ưu đãi xả kho", "package", "#64748b", true},
	{seed.TagFreeShippingID, "Miễn phí vận chuyển", "mien-phi-van-chuyen", "Sản phẩm hỗ trợ miễn phí vận chuyển", "truck", "#06b6d4", true},
}

var products = []productSeed{
	{seed.ProductIDs[0], seed.CatPhonesID, "iPhone 16 Pro Max", "iphone-16-pro-max", "Flagship Apple màn hình lớn, hiệu năng cao.", 34990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/iphone-16-pro-max-1.jpg", "https://res.cloudinary.com/demo/image/upload/v1/products/iphone-16-pro-max-2.jpg"}, `{"brand":"Apple","screen":"6.9 inch","warranty":"12 tháng"}`, true, []uuid.UUID{seed.TagNewArrivalID, seed.TagPremiumID, seed.TagBestSellerID}},
	{seed.ProductIDs[1], seed.CatPhonesID, "iPhone 16", "iphone-16", "iPhone thế hệ mới, cân bằng giữa hiệu năng và kích thước.", 22990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/iphone-16-1.jpg"}, `{"brand":"Apple","screen":"6.1 inch","warranty":"12 tháng"}`, true, []uuid.UUID{seed.TagNewArrivalID, seed.TagTrendingID}},
	{seed.ProductIDs[2], seed.CatPhonesID, "Samsung Galaxy S25 Ultra", "samsung-galaxy-s25-ultra", "Flagship Android cao cấp với camera mạnh.", 31990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/galaxy-s25-ultra-1.jpg"}, `{"brand":"Samsung","screen":"6.8 inch","warranty":"12 tháng"}`, true, []uuid.UUID{seed.TagPremiumID, seed.TagBestSellerID}},
	{seed.ProductIDs[7], seed.CatLaptopsID, "MacBook Pro 16 M4", "macbook-pro-16-m4", "Laptop hiệu năng cao cho lập trình và sáng tạo nội dung.", 64990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/macbook-pro-16-m4-1.jpg"}, `{"brand":"Apple","cpu":"M4","ram":"18GB"}`, true, []uuid.UUID{seed.TagPremiumID, seed.TagNewArrivalID}},
	{seed.ProductIDs[8], seed.CatLaptopsID, "MacBook Air 15 M4", "macbook-air-15-m4", "Laptop mỏng nhẹ màn hình lớn, pin tốt.", 32990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/macbook-air-15-m4-1.jpg"}, `{"brand":"Apple","cpu":"M4","ram":"16GB"}`, true, []uuid.UUID{seed.TagTrendingID}},
	{seed.ProductIDs[16], seed.CatMenID, "Áo thun nam basic", "ao-thun-nam-basic", "Áo thun cotton dễ phối đồ hằng ngày.", 199000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/ao-thun-nam-basic-1.jpg"}, `{"material":"Cotton","fit":"Regular"}`, true, []uuid.UUID{seed.TagBestSellerID, seed.TagFreeShippingID}},
	{seed.ProductIDs[17], seed.CatMenID, "Áo polo nam", "ao-polo-nam", "Áo polo nam lịch sự cho đi làm và đi chơi.", 299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/ao-polo-nam-1.jpg"}, `{"material":"Cotton pique","fit":"Regular"}`, true, []uuid.UUID{seed.TagBestSellerID}},
	{seed.ProductIDs[23], seed.CatWomenID, "Đầm nữ midi", "dam-nu-midi", "Đầm midi thanh lịch phù hợp nhiều dịp.", 599000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/dam-nu-midi-1.jpg"}, `{"material":"Polyester","style":"Elegant"}`, true, []uuid.UUID{seed.TagTrendingID, seed.TagGiftIdeaID}},
	{seed.ProductIDs[30], seed.CatShoesID, "Giày chạy bộ Nike", "giay-chay-bo-nike", "Giày chạy bộ nhẹ, êm và bám tốt.", 2299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/giay-chay-bo-nike-1.jpg"}, `{"brand":"Nike","sport":"Running"}`, true, []uuid.UUID{seed.TagBestSellerID, seed.TagSaleID}},
	{seed.ProductIDs[36], seed.CatAccessoriesID, "Balo laptop", "balo-laptop", "Balo laptop chống sốc, nhiều ngăn tiện dụng.", 699000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/balo-laptop-1.jpg"}, `{"capacity":"25L","water_resistant":true}`, true, []uuid.UUID{seed.TagGiftIdeaID}},
	{seed.ProductIDs[41], seed.CatAccessoriesID, "Tai nghe Bluetooth", "tai-nghe-bluetooth", "Tai nghe không dây chống ồn, pin lâu.", 1299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/tai-nghe-bluetooth-1.jpg"}, `{"connection":"Bluetooth 5.3","battery":"30h"}`, true, []uuid.UUID{seed.TagTrendingID, seed.TagBestSellerID}},
	{seed.ProductIDs[48], seed.CatHomeID, "Nồi chiên không dầu", "noi-chien-khong-dau", "Nồi chiên không dầu dung tích lớn cho gia đình.", 1799000, []string{"https://res.cloudinary.com/demo/image/upload/v1/products/noi-chien-khong-dau-1.jpg"}, `{"capacity":"6L","power":"1700W"}`, true, []uuid.UUID{seed.TagSaleID, seed.TagGiftIdeaID}},
}

var variants = []variantSeed{
	{seed.VariantIDs[0], seed.ProductIDs[0], "IP16PM-256-TN", "256GB Titan tự nhiên", 34990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/ip16pm-256-tn.jpg"}, `{"storage":"256GB","color":"Titan tự nhiên"}`, 50, 2, 5, false},
	{seed.VariantIDs[1], seed.ProductIDs[0], "IP16PM-512-DT", "512GB Titan đen", 39990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/ip16pm-512-dt.jpg"}, `{"storage":"512GB","color":"Titan đen"}`, 35, 1, 5, false},
	{seed.VariantIDs[3], seed.ProductIDs[1], "IP16-128-BL", "128GB Blue", 22990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/ip16-128-blue.jpg"}, `{"storage":"128GB","color":"Blue"}`, 80, 0, 10, false},
	{seed.VariantIDs[6], seed.ProductIDs[2], "S25U-256-BK", "256GB Đen", 31990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/s25u-256-black.jpg"}, `{"storage":"256GB","color":"Đen"}`, 60, 3, 5, false},
	{seed.VariantIDs[21], seed.ProductIDs[7], "MBP16M4-18-512", "18GB RAM 512GB SSD", 64990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/mbp16m4-18-512.jpg"}, `{"ram":"18GB","storage":"512GB"}`, 20, 1, 3, false},
	{seed.VariantIDs[24], seed.ProductIDs[8], "MBA15M4-16-256", "16GB RAM 256GB SSD", 32990000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/mba15m4-16-256.jpg"}, `{"ram":"16GB","storage":"256GB"}`, 28, 0, 3, false},
	{seed.VariantIDs[48], seed.ProductIDs[16], "TSHIRT-M-BLACK", "Size M Đen", 199000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/tshirt-m-black.jpg"}, `{"size":"M","color":"Đen"}`, 200, 5, 20, false},
	{seed.VariantIDs[49], seed.ProductIDs[16], "TSHIRT-L-WHITE", "Size L Trắng", 199000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/tshirt-l-white.jpg"}, `{"size":"L","color":"Trắng"}`, 180, 4, 20, false},
	{seed.VariantIDs[51], seed.ProductIDs[17], "POLO-M-NAVY", "Size M Navy", 299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/polo-m-navy.jpg"}, `{"size":"M","color":"Navy"}`, 120, 2, 15, false},
	{seed.VariantIDs[69], seed.ProductIDs[23], "DRESS-M-BEIGE", "Size M Beige", 599000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/dress-m-beige.jpg"}, `{"size":"M","color":"Beige"}`, 75, 1, 10, false},
	{seed.VariantIDs[90], seed.ProductIDs[30], "NIKE-RUN-42", "Size 42", 2299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/nike-run-42.jpg"}, `{"size":"42","color":"Đen"}`, 65, 3, 8, false},
	{seed.VariantIDs[108], seed.ProductIDs[36], "BALO-25L-BLACK", "25L Đen", 699000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/balo-25l-black.jpg"}, `{"capacity":"25L","color":"Đen"}`, 90, 0, 10, false},
	{seed.VariantIDs[123], seed.ProductIDs[41], "HEADPHONE-BT-BLACK", "Đen", 1299000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/headphone-bt-black.jpg"}, `{"color":"Đen","noise_canceling":true}`, 55, 2, 8, false},
	{seed.VariantIDs[144], seed.ProductIDs[48], "AIRFRYER-6L", "Dung tích 6L", 1799000, []string{"https://res.cloudinary.com/demo/image/upload/v1/variants/airfryer-6l.jpg"}, `{"capacity":"6L"}`, 40, 1, 5, false},
}

func main() {
	start := time.Now()
	pool := seed.ConnectDB()
	defer pool.Close()
	ctx := context.Background()

	seed.TruncateTables(ctx, pool,
		"promotion_usages",
		"promotion_products",
		"promotion_categories",
		"flash_sale_items",
		"flash_sales",
		"bulk_discount_tiers",
		"stock_movements",
		"reviews",
		"product_tags",
		"variants",
		"products",
		"tags",
		"categories",
		"promotions",
	)

	seedCategories(ctx, pool)
	seedTags(ctx, pool)
	seedProducts(ctx, pool)
	seedVariants(ctx, pool)
	seedProductTags(ctx, pool)
	seedReviews(ctx, pool)
	seedPromotions(ctx, pool)
	seedStockMovements(ctx, pool)
	seedFlashSales(ctx, pool)
	seedBulkDiscountTiers(ctx, pool)

	printSummary(ctx, pool, start)
}

func seedCategories(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding categories...")
	for _, c := range categories {
		mustExec(ctx, pool, `
			INSERT INTO categories (id, name, slug, path, level, is_active)
			VALUES ($1, $2, $3, $4::ltree, $5, $6)`,
			c.id, c.name, c.slug, c.path, c.level, c.isActive,
		)
	}
}

func seedTags(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding tags...")
	for _, t := range tags {
		mustExec(ctx, pool, `
			INSERT INTO tags (id, name, slug, description, icon, color, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			t.id, t.name, t.slug, t.description, t.icon, t.color, t.isActive,
		)
	}
}

func seedProducts(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding products...")
	for _, p := range products {
		mustExec(ctx, pool, `
			INSERT INTO products (id, category_id, name, slug, description, base_price, images, attributes, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7::TEXT[], $8::JSONB, $9)`,
			p.id, p.categoryID, p.name, p.slug, p.description, p.basePrice, p.images, p.attributes, p.isActive,
		)
	}
}

func seedVariants(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding variants...")
	for _, v := range variants {
		mustExec(ctx, pool, `
			INSERT INTO variants (id, product_id, sku, name, price, images, attributes, stock, reserved_stock, low_stock_threshold, allow_pre_order)
			VALUES ($1, $2, $3, $4, $5, $6::TEXT[], $7::JSONB, $8, $9, $10, $11)`,
			v.id, v.productID, v.sku, v.name, v.price, v.images, v.attributes, v.stock, v.reservedStock, v.lowStockThreshold, v.allowPreOrder,
		)
	}
}

func seedProductTags(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding product tags...")
	for _, p := range products {
		for _, tagID := range p.tagIDs {
			mustExec(ctx, pool, `
				INSERT INTO product_tags (product_id, tag_id)
				VALUES ($1, $2)`,
				p.id, tagID,
			)
		}
	}
}

func seedReviews(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding reviews...")
	reviews := []struct {
		productID uuid.UUID
		userID    uuid.UUID
		orderID   uuid.UUID
		rating    int
		comment   string
		images    []string
		approved  bool
	}{
		{seed.ProductIDs[0], seed.UserNormalID, seed.OrderIDs[0], 5, "Máy đẹp, hiệu năng rất tốt.", []string{}, true},
		{seed.ProductIDs[16], seed.UserNormalID, seed.OrderIDs[1], 4, "Áo mặc thoải mái, đúng size.", []string{}, true},
		{seed.ProductIDs[30], seed.UserModeratorID, seed.OrderIDs[2], 5, "Giày êm, chạy bộ ổn.", []string{}, true},
	}
	for _, r := range reviews {
		mustExec(ctx, pool, `
			INSERT INTO reviews (product_id, user_id, order_id, rating, comment, images, is_approved)
			VALUES ($1, $2, $3, $4, $5, $6::TEXT[], $7)`,
			r.productID, r.userID, r.orderID, r.rating, r.comment, r.images, r.approved,
		)
	}
}

func seedPromotions(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding promotions...")
	mustExec(ctx, pool, `
		INSERT INTO promotions (id, name, description, discount_type, discount_value, target_type, coupon_code, min_order_amount, max_discount_amount, usage_limit, per_user_limit, start_date, end_date, is_active)
		VALUES
			('019d90d3-68e0-76ff-9e07-ec01e9be5001', 'Giảm 10% điện thoại', 'Ưu đãi cho nhóm điện thoại', 'percentage', 10, 'category', 'PHONE10', 5000000, 3000000, 1000, 1, NOW() - INTERVAL '7 days', NOW() + INTERVAL '30 days', TRUE),
			('019d90d3-68e0-76ff-9e07-ec01e9be5002', 'Giảm 100K đơn từ 1 triệu', 'Áp dụng toàn đơn hàng', 'fixed_amount', 100000, 'order', 'ORDER100K', 1000000, NULL, 2000, 2, NOW() - INTERVAL '7 days', NOW() + INTERVAL '45 days', TRUE),
			('019d90d3-68e0-76ff-9e07-ec01e9be5003', 'Giảm 15% phụ kiện', 'Ưu đãi phụ kiện công nghệ', 'percentage', 15, 'product', 'ACC15', 0, 500000, 500, 1, NOW() - INTERVAL '3 days', NOW() + INTERVAL '20 days', TRUE)`)
	mustExec(ctx, pool, `INSERT INTO promotion_categories (promotion_id, category_id) VALUES ('019d90d3-68e0-76ff-9e07-ec01e9be5001', $1)`, seed.CatPhonesID)
	mustExec(ctx, pool, `INSERT INTO promotion_products (promotion_id, product_id) VALUES ('019d90d3-68e0-76ff-9e07-ec01e9be5003', $1), ('019d90d3-68e0-76ff-9e07-ec01e9be5003', $2)`, seed.ProductIDs[36], seed.ProductIDs[41])
}

func seedStockMovements(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding stock movements...")
	for _, v := range variants {
		mustExec(ctx, pool, `
			INSERT INTO stock_movements (variant_id, type, delta, stock_before, stock_after, reserved_stock_before, reserved_stock_after, note)
			VALUES ($1, 'restock', $2, 0, $2, 0, 0, 'Seed tồn kho ban đầu')`,
			v.id, v.stock,
		)
	}
}

func seedFlashSales(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding flash sales...")
	mustExec(ctx, pool, `
		INSERT INTO flash_sales (id, name, description, start_time, end_time, status, is_active)
		VALUES
			('019d90d3-68e0-76ff-9e07-ec01e9be6001', 'Flash Sale cuối tuần', 'Giảm mạnh sản phẩm hot', NOW() - INTERVAL '1 hour', NOW() + INTERVAL '2 days', 'active', TRUE),
			('019d90d3-68e0-76ff-9e07-ec01e9be6002', 'Flash Sale tháng sau', 'Chương trình sắp diễn ra', NOW() + INTERVAL '10 days', NOW() + INTERVAL '12 days', 'scheduled', TRUE)`)
	mustExec(ctx, pool, `
		INSERT INTO flash_sale_items (flash_sale_id, variant_id, flash_price, original_price, stock_limit)
		VALUES
			('019d90d3-68e0-76ff-9e07-ec01e9be6001', $1, 31990000, 34990000, 20),
			('019d90d3-68e0-76ff-9e07-ec01e9be6001', $2, 999000, 1299000, 30),
			('019d90d3-68e0-76ff-9e07-ec01e9be6002', $3, 1499000, 1799000, 25)`,
		seed.VariantIDs[0], seed.VariantIDs[123], seed.VariantIDs[144],
	)
}

func seedBulkDiscountTiers(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding bulk discount tiers...")
	mustExec(ctx, pool, `
		INSERT INTO bulk_discount_tiers (product_id, category_id, min_quantity, discount_type, discount_value, is_active)
		VALUES
			($1, NULL, 3, 'percentage', 5, TRUE),
			($1, NULL, 5, 'percentage', 10, TRUE),
			(NULL, $2, 2, 'fixed_amount', 50000, TRUE),
			(NULL, $3, 3, 'percentage', 7, TRUE)`,
		seed.ProductIDs[16], seed.CatShoesID, seed.CatAccessoriesID,
	)
}

func printSummary(ctx context.Context, pool *pgxpool.Pool, start time.Time) {
	tables := []string{"categories", "tags", "products", "variants", "product_tags", "reviews", "promotions", "promotion_products", "promotion_categories", "stock_movements", "flash_sales", "flash_sale_items", "bulk_discount_tiers"}
	log.Println("═══════════════════════════════════════════")
	log.Println("      PRODUCT-SERVICE SEED COMPLETE")
	log.Println("═══════════════════════════════════════════")
	for _, table := range tables {
		var count int
		pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		log.Printf("%-28s %d", table+":", count)
	}
	log.Printf("Seed took: %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}

func mustExec(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) {
	if _, err := pool.Exec(ctx, sql, args...); err != nil {
		log.Fatalf("seed exec failed: %v\nSQL: %s", err, sql)
	}
}
