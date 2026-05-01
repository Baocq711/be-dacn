package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	serviceName = "PRODUCT-SERVICE"

	defaultProductBrand  = "Local Studio"
	defaultProductGender = "Unisex"

	totalProducts = 100
	totalVariants = 1000

	minVariantPerProduct = 1
	maxVariantPerProduct = 24

	childCategoryLevel = 2

	minProductPriceMultiplier   = 2
	productPriceMultiplierRange = 15
	productPriceStep            = int64(50_000)

	variantPriceDiffRange = 5
	variantPriceStep      = int64(10_000)

	minProductTagCount = 2
	productTagRange    = 3

	minStockQuantity     = 10
	stockQuantityRange   = 150
	reservedStockRange   = 5
	lowStockThreshold    = int64(5)
	preOrderEnabledValue = 1

	activeStatus    = "active"
	scheduledStatus = "scheduled"

	discountTypePercentage  = "percentage"
	discountTypeFixedAmount = "fixed_amount"

	promotionTargetCategory = "category"
	promotionTargetProduct  = "product"
	promotionTargetOrder    = "order"

	stockMovementTypeRestock = "restock"
	initialStockNote         = "Seed tồn kho ban đầu"

	categorySlugMenTShirt    = "ao-thun-nam"
	categorySlugMenPants     = "quan-jeans-nam"
	categorySlugWomenBlouses = "ao-kieu-nu"
	categorySlugWomenPants   = "quan-tay-nu"

	promotionProductIndexA = 16
	promotionProductIndexB = 36
	promotionProductIndexC = 41

	bulkDiscountProductIndex = 16

	reviewProductIndexA = 0
	reviewProductIndexB = 16
	reviewProductIndexC = 30

	flashSaleVariantIndexA = 0
	flashSaleVariantIndexB = 123
	flashSaleVariantIndexC = 144

	firstFlashSaleDiscountPercent  = int64(20)
	secondFlashSaleDiscountPercent = int64(25)
	thirdFlashSaleDiscountPercent  = int64(15)

	firstFlashSaleStockLimit  = int64(20)
	secondFlashSaleStockLimit = int64(30)
	thirdFlashSaleStockLimit  = int64(25)

	hourDuration = time.Hour
	dayDuration  = 24 * time.Hour
)

var truncateTableNames = []string{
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
}

var summaryTableNames = []string{
	"categories",
	"tags",
	"products",
	"variants",
	"product_tags",
	"reviews",
	"promotions",
	"promotion_products",
	"promotion_categories",
	"stock_movements",
	"flash_sales",
	"flash_sale_items",
	"bulk_discount_tiers",
}

var colors = []string{
	"Đen",
	"Trắng",
	"Xanh Navy",
	"Beige",
	"Nâu",
	"Đỏ",
	"Xám",
	"Hồng",
	"Xanh Rêu",
}

var colorSkuCodes = map[string]string{
	"Đen":       "DEN",
	"Trắng":     "TRANG",
	"Xanh Navy": "NAVY",
	"Beige":     "BEIGE",
	"Nâu":       "NAU",
	"Đỏ":        "DO",
	"Xám":       "XAM",
	"Hồng":      "HONG",
	"Xanh Rêu":  "REU",
}

var sizes = []string{
	"XS",
	"S",
	"M",
	"L",
	"XL",
	"XXL",
}

var materials = []string{
	"100% Cotton",
	"Cotton Compact",
	"Linen",
	"Denim",
	"Kaki",
	"Polyester",
	"Kate",
	"Lụa",
	"Len",
}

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

type reviewSeed struct {
	productID uuid.UUID
	userID    uuid.UUID
	orderID   uuid.UUID
	rating    int
	comment   string
	images    []string
	approved  bool
}

type promotionSeed struct {
	id                uuid.UUID
	name              string
	description       string
	discountType      string
	discountValue     int64
	targetType        string
	couponCode        string
	minOrderAmount    int64
	maxDiscountAmount *int64
	usageLimit        int64
	perUserLimit      int64
	startDate         time.Time
	endDate           time.Time
	isActive          bool
	categoryIDs       []uuid.UUID
	productIDs        []uuid.UUID
}

type flashSaleSeed struct {
	id          uuid.UUID
	name        string
	description string
	startTime   time.Time
	endTime     time.Time
	status      string
	isActive    bool
	items       []flashSaleItemSeed
}

type flashSaleItemSeed struct {
	variantID     uuid.UUID
	flashPrice    int64
	originalPrice int64
	stockLimit    int64
}

type bulkDiscountTierSeed struct {
	productID     *uuid.UUID
	categoryID    *uuid.UUID
	minQuantity   int64
	discountType  string
	discountValue int64
	isActive      bool
}

type seedData struct {
	categories        []categorySeed
	tags              []tagSeed
	products          []productSeed
	variants          []variantSeed
	reviews           []reviewSeed
	promotions        []promotionSeed
	flashSales        []flashSaleSeed
	bulkDiscountTiers []bulkDiscountTierSeed
}

type variantCombo struct {
	color string
	size  string
}

var fashionCategories = []categorySeed{
	{id: uuidV7(), name: "Thời trang Nam", slug: "thoi-trang-nam", path: "thoi_trang_nam", level: 1, isActive: true},
	{id: uuidV7(), name: "Áo thun nam", slug: "ao-thun-nam", path: "thoi_trang_nam.ao_thun", level: 2, isActive: true},
	{id: uuidV7(), name: "Áo sơ mi nam", slug: "ao-so-mi-nam", path: "thoi_trang_nam.ao_so_mi", level: 2, isActive: true},
	{id: uuidV7(), name: "Áo khoác nam", slug: "ao-khoac-nam", path: "thoi_trang_nam.ao_khoac", level: 2, isActive: true},
	{id: uuidV7(), name: "Quần Jeans nam", slug: "quan-jeans-nam", path: "thoi_trang_nam.quan_jeans", level: 2, isActive: true},
	{id: uuidV7(), name: "Quần Kaki nam", slug: "quan-kaki-nam", path: "thoi_trang_nam.quan_kaki", level: 2, isActive: true},
	{id: uuidV7(), name: "Thời trang Nữ", slug: "thoi-trang-nu", path: "thoi_trang_nu", level: 1, isActive: true},
	{id: uuidV7(), name: "Áo kiểu nữ", slug: "ao-kieu-nu", path: "thoi_trang_nu.ao_kieu", level: 2, isActive: true},
	{id: uuidV7(), name: "Áo sơ mi nữ", slug: "ao-so-mi-nu", path: "thoi_trang_nu.ao_so_mi", level: 2, isActive: true},
	{id: uuidV7(), name: "Áo khoác nữ", slug: "ao-khoac-nu", path: "thoi_trang_nu.ao_khoac", level: 2, isActive: true},
	{id: uuidV7(), name: "Quần tây nữ", slug: "quan-tay-nu", path: "thoi_trang_nu.quan_tay", level: 2, isActive: true},
	{id: uuidV7(), name: "Quần Jeans nữ", slug: "quan-jeans-nu", path: "thoi_trang_nu.quan_jeans", level: 2, isActive: true},
}
var fashionTags = []tagSeed{
	{id: uuidV7(), name: "Bộ sưu tập Hè", slug: "bst-he", description: "Trang phục mùa hè", icon: "sun", color: "#fbbf24", isActive: true},
	{id: uuidV7(), name: "Bộ sưu tập Đông", slug: "bst-dong", description: "Trang phục mùa đông", icon: "snowflake", color: "#38bdf8", isActive: true},
	{id: uuidV7(), name: "Hàng Mới Về", slug: "new-arrival", description: "Sản phẩm vừa lên kệ", icon: "sparkles", color: "#0ea5e9", isActive: true},
	{id: uuidV7(), name: "Best Seller", slug: "best-seller", description: "Bán chạy nhất", icon: "flame", color: "#f97316", isActive: true},
	{id: uuidV7(), name: "Oversize", slug: "oversize", description: "Form rộng thoải mái", icon: "maximize", color: "#a855f7", isActive: true},
	{id: uuidV7(), name: "Slim Fit", slug: "slim-fit", description: "Form ôm tôn dáng", icon: "minimize", color: "#10b981", isActive: true},
	{id: uuidV7(), name: "Unisex", slug: "unisex", description: "Mọi giới tính", icon: "users", color: "#64748b", isActive: true},
	{id: uuidV7(), name: "Local Brand", slug: "local-brand", description: "Thương hiệu trong nước", icon: "award", color: "#ef4444", isActive: true},
	{id: uuidV7(), name: "Eco Friendly", slug: "eco-friendly", description: "Thân thiện môi trường", icon: "leaf", color: "#22c55e", isActive: true},
	{id: uuidV7(), name: "Clearance", slug: "clearance", description: "Xả kho giảm giá", icon: "tag", color: "#e11d48", isActive: true},
}

func uuidV7() uuid.UUID {
	id, err := uuid.NewV7()
	if err != nil {
		log.Fatalf("generate uuid v7 failed: %v", err)
	}

	return id
}

func GetSeedData() seedData {
	now := time.Now().UTC()
	rng := rand.New(rand.NewSource(now.UnixNano()))

	categories := fashionCategories
	tags := fashionTags

	products, variants := buildProductsAndVariants(rng, categories, tags)

	return seedData{
		categories:        categories,
		tags:              tags,
		products:          products,
		variants:          variants,
		reviews:           buildReviews(products),
		promotions:        buildPromotions(now, categories, products),
		flashSales:        buildFlashSales(now, variants),
		bulkDiscountTiers: buildBulkDiscountTiers(categories, products),
	}
}

func buildProductsAndVariants(rng *rand.Rand, categories []categorySeed, tags []tagSeed) ([]productSeed, []variantSeed) {
	var products []productSeed
	var variants []variantSeed

	childCategories := filterCategoriesByLevel(categories, childCategoryLevel)
	variantCounts := distributeVariantCounts(rng)
	allCombos := buildVariantCombos(colors, sizes)

	for productIndex := 0; productIndex < totalProducts; productIndex++ {
		productID := uuidV7()
		category := childCategories[rng.Intn(len(childCategories))]
		material := materials[rng.Intn(len(materials))]
		basePrice := generateBasePrice(rng)
		productName := fmt.Sprintf("%s %s MS%03d", category.name, material, productIndex+1)

		product := productSeed{
			id:          productID,
			categoryID:  category.id,
			name:        productName,
			slug:        fmt.Sprintf("%s-ms%03d", category.slug, productIndex+1),
			description: fmt.Sprintf("%s chất liệu %s cao cấp, thiết kế hiện đại.", category.name, material),
			basePrice:   basePrice,
			images:      productImageUrls(productName, productIndex),
			attributes: mustJSON(map[string]any{
				"material": material,
				"brand":    defaultProductBrand,
				"gender":   defaultProductGender,
			}),
			isActive: true,
			tagIDs:   randomUniqueTagIDs(rng, tags),
		}

		products = append(products, product)

		productVariants := buildVariantsForProduct(rng, product, productIndex, variantCounts[productIndex], allCombos)
		variants = append(variants, productVariants...)
	}

	return products, variants
}

func buildVariantsForProduct(
	rng *rand.Rand,
	product productSeed,
	productIndex int,
	variantCount int,
	allCombos []variantCombo,
) []variantSeed {
	shuffledCombos := make([]variantCombo, len(allCombos))
	copy(shuffledCombos, allCombos)

	rng.Shuffle(len(shuffledCombos), func(i, j int) {
		shuffledCombos[i], shuffledCombos[j] = shuffledCombos[j], shuffledCombos[i]
	})

	var variants []variantSeed
	for variantIndex := 0; variantIndex < variantCount; variantIndex++ {
		color := shuffledCombos[variantIndex].color
		size := shuffledCombos[variantIndex].size
		priceDiff := int64(rng.Intn(variantPriceDiffRange)) * variantPriceStep

		variants = append(variants, variantSeed{
			id:        uuidV7(),
			productID: product.id,
			sku:       fmt.Sprintf("SKU-%03d-%s-%s", productIndex+1, skuPart(color), skuPart(size)),
			name:      fmt.Sprintf("Màu %s - Size %s", color, size),
			price:     product.basePrice + priceDiff,
			images:    variantImageUrls(product.name, color, size, productIndex, variantIndex),
			attributes: mustJSON(map[string]any{
				"color": color,
				"size":  size,
			}),
			stock:             int64(rng.Intn(stockQuantityRange) + minStockQuantity),
			reservedStock:     int64(rng.Intn(reservedStockRange)),
			lowStockThreshold: lowStockThreshold,
			allowPreOrder:     rng.Intn(2) == preOrderEnabledValue,
		})
	}

	return variants
}

func buildReviews(products []productSeed) []reviewSeed {
	return []reviewSeed{
		{
			productID: pickProduct(products, reviewProductIndexA).id,
			userID:    seed.UserNormalID,
			orderID:   seed.OrderIDs[0],
			rating:    5,
			comment:   "Chất vải đẹp, mặc thoáng và đúng mô tả.",
			images:    []string{},
			approved:  true,
		},
		{
			productID: pickProduct(products, reviewProductIndexB).id,
			userID:    seed.UserNormalID,
			orderID:   seed.OrderIDs[1],
			rating:    4,
			comment:   "Form áo đẹp, giao hàng nhanh, đóng gói cẩn thận.",
			images:    []string{},
			approved:  true,
		},
		{
			productID: pickProduct(products, reviewProductIndexC).id,
			userID:    seed.UserModeratorID,
			orderID:   seed.OrderIDs[2],
			rating:    5,
			comment:   "Sản phẩm rất ổn trong tầm giá, sẽ mua thêm màu khác.",
			images:    []string{},
			approved:  true,
		},
	}
}

func buildPromotions(now time.Time, categories []categorySeed, products []productSeed) []promotionSeed {
	menTShirtCategoryID := mustCategoryID(categories, categorySlugMenTShirt)
	blouseCategoryID := mustCategoryID(categories, categorySlugWomenBlouses)

	return []promotionSeed{
		{
			id:                uuidV7(),
			name:              "Giảm 10% áo thun nam",
			description:       "Ưu đãi cho nhóm áo thun nam",
			discountType:      discountTypePercentage,
			discountValue:     10,
			targetType:        promotionTargetCategory,
			couponCode:        "AOTHUN10",
			minOrderAmount:    500_000,
			maxDiscountAmount: int64Ptr(300_000),
			usageLimit:        1000,
			perUserLimit:      1,
			startDate:         now.Add(-7 * dayDuration),
			endDate:           now.Add(30 * dayDuration),
			isActive:          true,
			categoryIDs:       []uuid.UUID{menTShirtCategoryID},
		},
		{
			id:             uuidV7(),
			name:           "Giảm 100K đơn từ 1 triệu",
			description:    "Áp dụng toàn đơn hàng",
			discountType:   discountTypeFixedAmount,
			discountValue:  100_000,
			targetType:     promotionTargetOrder,
			couponCode:     "ORDER100K",
			minOrderAmount: 1_000_000,
			usageLimit:     2000,
			perUserLimit:   2,
			startDate:      now.Add(-7 * dayDuration),
			endDate:        now.Add(45 * dayDuration),
			isActive:       true,
		},
		{
			id:                uuidV7(),
			name:              "Giảm 15% áo/quần hot",
			description:       "Ưu đãi cho một số sản phẩm áo/quần đang bán tốt",
			discountType:      discountTypePercentage,
			discountValue:     15,
			targetType:        promotionTargetProduct,
			couponCode:        "HOT15",
			minOrderAmount:    0,
			maxDiscountAmount: int64Ptr(500_000),
			usageLimit:        500,
			perUserLimit:      1,
			startDate:         now.Add(-3 * dayDuration),
			endDate:           now.Add(20 * dayDuration),
			isActive:          true,
			categoryIDs:       []uuid.UUID{blouseCategoryID},
			productIDs: []uuid.UUID{
				pickProduct(products, promotionProductIndexB).id,
				pickProduct(products, promotionProductIndexC).id,
			},
		},
	}
}

func buildFlashSales(now time.Time, variants []variantSeed) []flashSaleSeed {
	firstVariant := pickVariant(variants, flashSaleVariantIndexA)
	secondVariant := pickVariant(variants, flashSaleVariantIndexB)
	thirdVariant := pickVariant(variants, flashSaleVariantIndexC)

	return []flashSaleSeed{
		{
			id:          uuidV7(),
			name:        "Flash Sale cuối tuần",
			description: "Giảm mạnh các sản phẩm thời trang hot",
			startTime:   now.Add(-1 * hourDuration),
			endTime:     now.Add(2 * dayDuration),
			status:      activeStatus,
			isActive:    true,
			items: []flashSaleItemSeed{
				buildFlashSaleItem(firstVariant, firstFlashSaleDiscountPercent, firstFlashSaleStockLimit),
				buildFlashSaleItem(secondVariant, secondFlashSaleDiscountPercent, secondFlashSaleStockLimit),
			},
		},
		{
			id:          uuidV7(),
			name:        "Flash Sale tháng sau",
			description: "Chương trình ưu đãi sắp diễn ra",
			startTime:   now.Add(10 * dayDuration),
			endTime:     now.Add(12 * dayDuration),
			status:      scheduledStatus,
			isActive:    true,
			items: []flashSaleItemSeed{
				buildFlashSaleItem(thirdVariant, thirdFlashSaleDiscountPercent, thirdFlashSaleStockLimit),
			},
		},
	}
}

func buildBulkDiscountTiers(categories []categorySeed, products []productSeed) []bulkDiscountTierSeed {
	productID := pickProduct(products, bulkDiscountProductIndex).id
	menPantsCategoryID := mustCategoryID(categories, categorySlugMenPants)
	womenPantsCategoryID := mustCategoryID(categories, categorySlugWomenPants)

	return []bulkDiscountTierSeed{
		{
			productID:     uuidPtr(productID),
			minQuantity:   3,
			discountType:  discountTypePercentage,
			discountValue: 5,
			isActive:      true,
		},
		{
			productID:     uuidPtr(productID),
			minQuantity:   5,
			discountType:  discountTypePercentage,
			discountValue: 10,
			isActive:      true,
		},
		{
			categoryID:    uuidPtr(menPantsCategoryID),
			minQuantity:   2,
			discountType:  discountTypeFixedAmount,
			discountValue: 50_000,
			isActive:      true,
		},
		{
			categoryID:    uuidPtr(womenPantsCategoryID),
			minQuantity:   3,
			discountType:  discountTypePercentage,
			discountValue: 7,
			isActive:      true,
		},
	}
}

func main() {
	start := time.Now()
	ctx := context.Background()

	pool := seed.ConnectDB()
	defer pool.Close()

	seed.TruncateTables(ctx, pool, truncateTableNames...)

	data := GetSeedData()

	seedCategories(ctx, pool, data.categories)
	seedTags(ctx, pool, data.tags)
	seedProducts(ctx, pool, data.products)
	seedVariants(ctx, pool, data.variants)
	seedProductTags(ctx, pool, data.products)
	seedReviews(ctx, pool, data.reviews)
	seedPromotions(ctx, pool, data.promotions)
	seedStockMovements(ctx, pool, data.variants)
	seedFlashSales(ctx, pool, data.flashSales)
	seedBulkDiscountTiers(ctx, pool, data.bulkDiscountTiers)

	printSummary(ctx, pool, start)
}

func seedCategories(ctx context.Context, pool *pgxpool.Pool, categories []categorySeed) {
	log.Println("Seeding categories...")

	for _, category := range categories {
		mustExec(ctx, pool, `
			INSERT INTO categories (id, name, slug, path, level, is_active)
			VALUES ($1, $2, $3, $4::LTREE, $5, $6)`,
			category.id,
			category.name,
			category.slug,
			category.path,
			category.level,
			category.isActive,
		)
	}
}

func seedTags(ctx context.Context, pool *pgxpool.Pool, tags []tagSeed) {
	log.Println("Seeding tags...")

	for _, tag := range tags {
		mustExec(ctx, pool, `
			INSERT INTO tags (id, name, slug, description, icon, color, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tag.id,
			tag.name,
			tag.slug,
			tag.description,
			tag.icon,
			tag.color,
			tag.isActive,
		)
	}
}

func seedProducts(ctx context.Context, pool *pgxpool.Pool, products []productSeed) {
	log.Println("Seeding products...")

	for _, product := range products {
		mustExec(ctx, pool, `
			INSERT INTO products (id, category_id, name, slug, description, base_price, images, attributes, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7::TEXT[], $8::JSONB, $9)`,
			product.id,
			product.categoryID,
			product.name,
			product.slug,
			product.description,
			product.basePrice,
			product.images,
			product.attributes,
			product.isActive,
		)
	}
}

func seedVariants(ctx context.Context, pool *pgxpool.Pool, variants []variantSeed) {
	log.Println("Seeding variants...")

	for _, variant := range variants {
		mustExec(ctx, pool, `
			INSERT INTO variants (id, product_id, sku, name, price, images, attributes, stock, reserved_stock, low_stock_threshold, allow_pre_order)
			VALUES ($1, $2, $3, $4, $5, $6::TEXT[], $7::JSONB, $8, $9, $10, $11)`,
			variant.id,
			variant.productID,
			variant.sku,
			variant.name,
			variant.price,
			variant.images,
			variant.attributes,
			variant.stock,
			variant.reservedStock,
			variant.lowStockThreshold,
			variant.allowPreOrder,
		)
	}
}

func seedProductTags(ctx context.Context, pool *pgxpool.Pool, products []productSeed) {
	log.Println("Seeding product tags...")

	for _, product := range products {
		for _, tagID := range product.tagIDs {
			mustExec(ctx, pool, `
				INSERT INTO product_tags (product_id, tag_id)
				VALUES ($1, $2)`,
				product.id,
				tagID,
			)
		}
	}
}

func seedReviews(ctx context.Context, pool *pgxpool.Pool, reviews []reviewSeed) {
	log.Println("Seeding reviews...")

	for _, review := range reviews {
		mustExec(ctx, pool, `
			INSERT INTO reviews (product_id, user_id, order_id, rating, comment, images, is_approved)
			VALUES ($1, $2, $3, $4, $5, $6::TEXT[], $7)`,
			review.productID,
			review.userID,
			review.orderID,
			review.rating,
			review.comment,
			review.images,
			review.approved,
		)
	}
}

func seedPromotions(ctx context.Context, pool *pgxpool.Pool, promotions []promotionSeed) {
	log.Println("Seeding promotions...")

	for _, promotion := range promotions {
		mustExec(ctx, pool, `
			INSERT INTO promotions (
				id,
				name,
				description,
				discount_type,
				discount_value,
				target_type,
				coupon_code,
				min_order_amount,
				max_discount_amount,
				usage_limit,
				per_user_limit,
				start_date,
				end_date,
				is_active
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
			promotion.id,
			promotion.name,
			promotion.description,
			promotion.discountType,
			promotion.discountValue,
			promotion.targetType,
			promotion.couponCode,
			promotion.minOrderAmount,
			nullableInt64(promotion.maxDiscountAmount),
			promotion.usageLimit,
			promotion.perUserLimit,
			promotion.startDate,
			promotion.endDate,
			promotion.isActive,
		)

		for _, categoryID := range promotion.categoryIDs {
			mustExec(ctx, pool, `
				INSERT INTO promotion_categories (promotion_id, category_id)
				VALUES ($1, $2)`,
				promotion.id,
				categoryID,
			)
		}

		for _, productID := range promotion.productIDs {
			mustExec(ctx, pool, `
				INSERT INTO promotion_products (promotion_id, product_id)
				VALUES ($1, $2)`,
				promotion.id,
				productID,
			)
		}
	}
}

func seedStockMovements(ctx context.Context, pool *pgxpool.Pool, variants []variantSeed) {
	log.Println("Seeding stock movements...")

	for _, variant := range variants {
		mustExec(ctx, pool, `
			INSERT INTO stock_movements (
				variant_id,
				type,
				delta,
				stock_before,
				stock_after,
				reserved_stock_before,
				reserved_stock_after,
				note
			)
			VALUES ($1, $2, $3, 0, $3, 0, 0, $4)`,
			variant.id,
			stockMovementTypeRestock,
			variant.stock,
			initialStockNote,
		)
	}
}

func seedFlashSales(ctx context.Context, pool *pgxpool.Pool, flashSales []flashSaleSeed) {
	log.Println("Seeding flash sales...")

	for _, flashSale := range flashSales {
		mustExec(ctx, pool, `
			INSERT INTO flash_sales (id, name, description, start_time, end_time, status, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			flashSale.id,
			flashSale.name,
			flashSale.description,
			flashSale.startTime,
			flashSale.endTime,
			flashSale.status,
			flashSale.isActive,
		)

		for _, item := range flashSale.items {
			mustExec(ctx, pool, `
				INSERT INTO flash_sale_items (flash_sale_id, variant_id, flash_price, original_price, stock_limit)
				VALUES ($1, $2, $3, $4, $5)`,
				flashSale.id,
				item.variantID,
				item.flashPrice,
				item.originalPrice,
				item.stockLimit,
			)
		}
	}
}

func seedBulkDiscountTiers(ctx context.Context, pool *pgxpool.Pool, tiers []bulkDiscountTierSeed) {
	log.Println("Seeding bulk discount tiers...")

	for _, tier := range tiers {
		mustExec(ctx, pool, `
			INSERT INTO bulk_discount_tiers (
				product_id,
				category_id,
				min_quantity,
				discount_type,
				discount_value,
				is_active
			)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			nullableUUID(tier.productID),
			nullableUUID(tier.categoryID),
			tier.minQuantity,
			tier.discountType,
			tier.discountValue,
			tier.isActive,
		)
	}
}

func printSummary(ctx context.Context, pool *pgxpool.Pool, start time.Time) {
	log.Println("═══════════════════════════════════════════")
	log.Printf("      %s SEED COMPLETE", serviceName)
	log.Println("═══════════════════════════════════════════")

	for _, table := range summaryTableNames {
		var count int

		if err := pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count); err != nil {
			log.Fatalf("count table %s failed: %v", table, err)
		}

		log.Printf("%-28s %d", table+":", count)
	}

	log.Printf("Seed took: %s", time.Since(start))
	log.Println("═══════════════════════════════════════════")
}

func distributeVariantCounts(rng *rand.Rand) []int {
	if totalVariants < totalProducts*minVariantPerProduct {
		log.Fatalf("totalVariants must be >= totalProducts * minVariantPerProduct")
	}

	if totalVariants > totalProducts*maxVariantPerProduct {
		log.Fatalf("totalVariants must be <= totalProducts * maxVariantPerProduct")
	}

	variantCounts := make([]int, totalProducts)
	for i := 0; i < totalProducts; i++ {
		variantCounts[i] = minVariantPerProduct
	}

	remainingVariants := totalVariants - totalProducts*minVariantPerProduct
	for remainingVariants > 0 {
		index := rng.Intn(totalProducts)
		if variantCounts[index] >= maxVariantPerProduct {
			continue
		}

		variantCounts[index]++
		remainingVariants--
	}

	return variantCounts
}

func buildVariantCombos(colors []string, sizes []string) []variantCombo {
	combos := make([]variantCombo, 0, len(colors)*len(sizes))

	for _, color := range colors {
		for _, size := range sizes {
			combos = append(combos, variantCombo{
				color: color,
				size:  size,
			})
		}
	}

	if maxVariantPerProduct > len(combos) {
		log.Fatalf("maxVariantPerProduct must be <= total variant combos")
	}

	return combos
}

func filterCategoriesByLevel(categories []categorySeed, level int) []categorySeed {
	var filteredCategories []categorySeed

	for _, category := range categories {
		if category.level == level {
			filteredCategories = append(filteredCategories, category)
		}
	}

	if len(filteredCategories) == 0 {
		log.Fatalf("category level %d not found", level)
	}

	return filteredCategories
}

func randomUniqueTagIDs(rng *rand.Rand, tags []tagSeed) []uuid.UUID {
	tagCount := rng.Intn(productTagRange) + minProductTagCount
	tagIDs := make([]uuid.UUID, 0, tagCount)
	usedTagIDs := make(map[uuid.UUID]struct{}, tagCount)

	for len(tagIDs) < tagCount {
		tag := tags[rng.Intn(len(tags))]
		if _, ok := usedTagIDs[tag.id]; ok {
			continue
		}

		usedTagIDs[tag.id] = struct{}{}
		tagIDs = append(tagIDs, tag.id)
	}

	return tagIDs
}

func generateBasePrice(rng *rand.Rand) int64 {
	priceMultiplier := rng.Intn(productPriceMultiplierRange) + minProductPriceMultiplier
	return int64(priceMultiplier) * productPriceStep
}

func productImageUrls(productName string, productIndex int) []string {
	return []string{
		placeholderImageUrl("800x1000", "f8fafc", "334155", fmt.Sprintf("%s ảnh %d", productName, 1)),
		placeholderImageUrl("800x1000", "f1f5f9", "0f172a", fmt.Sprintf("%s ảnh %d", productName, 2)),
	}
}

func variantImageUrls(productName string, color string, size string, productIndex int, variantIndex int) []string {
	return []string{
		placeholderImageUrl("800x1000", "f8fafc", "1e293b", fmt.Sprintf("%s %s %s", productName, color, size)),
	}
}

func placeholderImageUrl(size string, backgroundColor string, textColor string, text string) string {
	return fmt.Sprintf(
		"https://placehold.co/%s/%s/%s/png?text=%s&font=roboto",
		size,
		backgroundColor,
		textColor,
		url.QueryEscape(text),
	)
}

func skuPart(value string) string {
	if code, ok := colorSkuCodes[value]; ok {
		return code
	}

	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(value), " ", "-"))
}

func mustJSON(value any) string {
	bytes, err := json.Marshal(value)
	if err != nil {
		log.Fatalf("marshal seed json failed: %v", err)
	}

	return string(bytes)
}

func mustCategoryID(categories []categorySeed, slug string) uuid.UUID {
	for _, category := range categories {
		if category.slug == slug {
			return category.id
		}
	}

	log.Fatalf("category slug %q not found", slug)
	return uuid.Nil
}

func pickProduct(products []productSeed, index int) productSeed {
	if index < 0 || index >= len(products) {
		log.Fatalf("product index %d out of range, total products: %d", index, len(products))
	}

	return products[index]
}

func pickVariant(variants []variantSeed, index int) variantSeed {
	if index < 0 || index >= len(variants) {
		log.Fatalf("variant index %d out of range, total variants: %d", index, len(variants))
	}

	return variants[index]
}

func buildFlashSaleItem(variant variantSeed, discountPercent int64, stockLimit int64) flashSaleItemSeed {
	return flashSaleItemSeed{
		variantID:     variant.id,
		flashPrice:    discountPrice(variant.price, discountPercent),
		originalPrice: variant.price,
		stockLimit:    stockLimit,
	}
}

func discountPrice(originalPrice int64, discountPercent int64) int64 {
	discountedPrice := originalPrice * (100 - discountPercent) / 100
	return discountedPrice / 1000 * 1000
}

//go:fix inline
func int64Ptr(value int64) *int64 {
	return new(value)
}

//go:fix inline
func uuidPtr(value uuid.UUID) *uuid.UUID {
	return new(value)
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}

	return *value
}

func nullableUUID(value *uuid.UUID) any {
	if value == nil {
		return nil
	}

	return *value
}

func mustExec(ctx context.Context, pool *pgxpool.Pool, query string, args ...any) {
	if _, err := pool.Exec(ctx, query, args...); err != nil {
		log.Fatalf("seed exec failed: %v\nSQL: %s", err, query)
	}
}
