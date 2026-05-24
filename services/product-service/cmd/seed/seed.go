package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	serviceName      = "PRODUCT-SERVICE"
	seedRandomSource = int64(20260503)

	defaultProductBrand = "Local Studio"

	cloudinaryImageBaseURL = "https://res.cloudinary.com/drvlnmnze/image/upload/v1779628812"

	productImageCountPerProduct = 2
	productImageIndexStart      = 1
	productImageIndexCount      = 250

	variantImageCountPerVariant = 10
	variantImageIndexStart      = 251
	variantImageIndexCount      = 250

	totalProducts = 120
	totalVariants = 1200

	minVariantPerProduct = 4
	maxVariantPerProduct = 18

	leafCategoryLevel = 3

	shirtMinPriceMultiplier   = 3
	shirtPriceMultiplierRange = 14
	pantsMinPriceMultiplier   = 5
	pantsPriceMultiplierRange = 18
	productPriceStep          = int64(50_000)

	variantPriceDiffRange = 5
	variantPriceStep      = int64(10_000)

	minProductTagCount = 2
	productTagRange    = 4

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

	productTypeShirt = "shirt"
	productTypePants = "pants"

	genderMen    = "Nam"
	genderWomen  = "Nữ"
	genderUnisex = "Unisex"

	categorySlugMenTShirtBasic    = "ao-thun-basic-nam"
	categorySlugMenJeansSlim      = "quan-jeans-slim-nam"
	categorySlugWomenOfficeBlouse = "ao-kieu-cong-so-nu"
	categorySlugWomenOfficePants  = "quan-tay-cong-so-nu"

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
	"virtual_try_on",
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
	"virtual_try_on",
}

var colors = []string{
	"Đen",
	"Trắng",
	"Xanh Navy",
	"Beige",
	"Kem",
	"Nâu",
	"Đỏ",
	"Xám",
	"Hồng",
	"Xanh Rêu",
	"Xanh Pastel",
	"Ghi",
}

var colorSkuCodes = map[string]string{
	"Đen":         "DEN",
	"Trắng":       "TRANG",
	"Xanh Navy":   "NAVY",
	"Beige":       "BEIGE",
	"Kem":         "KEM",
	"Nâu":         "NAU",
	"Đỏ":          "DO",
	"Xám":         "XAM",
	"Hồng":        "HONG",
	"Xanh Rêu":    "REU",
	"Xanh Pastel": "PASTEL",
	"Ghi":         "GHI",
}

var sizes = []string{
	"XS",
	"S",
	"M",
	"L",
	"XL",
	"XXL",
}

var shirtMaterials = []string{
	"100% Cotton",
	"Cotton Compact",
	"Cotton USA",
	"Linen",
	"Kate",
	"Lụa",
	"Nỉ Cotton",
	"Len Mềm",
	"Polyester Cao Cấp",
}

var pantsMaterials = []string{
	"Denim",
	"Kaki",
	"Twill",
	"Linen",
	"Cotton Spandex",
	"Nỉ Cotton",
	"Polyester Cao Cấp",
}

var shirtStyles = []string{
	"Daily",
	"Premium",
	"Minimal",
	"Regular Fit",
	"Oversize",
	"Relaxed Fit",
	"Smart Casual",
	"Vintage",
}

var pantsStyles = []string{
	"Ống Đứng",
	"Ống Rộng",
	"Slim Fit",
	"Regular Fit",
	"Relaxed Fit",
	"Lưng Cao",
	"Smart Casual",
	"Utility",
}

type categorySeed struct {
	id          uuid.UUID
	name        string
	slug        string
	path        string
	level       int
	isActive    bool
	productType string
	gender      string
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
	id        uuid.UUID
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

type stockMovementSeed struct {
	id                  uuid.UUID
	variantID           uuid.UUID
	movementType        string
	delta               int64
	stockBefore         int64
	stockAfter          int64
	reservedStockBefore int64
	reservedStockAfter  int64
	note                string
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
	id            uuid.UUID
	variantID     uuid.UUID
	flashPrice    int64
	originalPrice int64
	stockLimit    int64
}

type bulkDiscountTierSeed struct {
	id            uuid.UUID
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
	stockMovements    []stockMovementSeed
	flashSales        []flashSaleSeed
	bulkDiscountTiers []bulkDiscountTierSeed
}

type variantCombo struct {
	color string
	size  string
}

var fashionCategories = []categorySeed{
	{id: seed.CategoryIDs[0], name: "Thời trang Nam", slug: "thoi-trang-nam", path: "thoi_trang_nam", level: 1, isActive: true, gender: genderMen},
	{id: seed.CategoryIDs[1], name: "Áo nam", slug: "ao-nam", path: "thoi_trang_nam.ao_nam", level: 2, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[2], name: "Áo thun basic nam", slug: "ao-thun-basic-nam", path: "thoi_trang_nam.ao_nam.ao_thun_basic", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[3], name: "Áo thun oversize nam", slug: "ao-thun-oversize-nam", path: "thoi_trang_nam.ao_nam.ao_thun_oversize", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[4], name: "Áo polo nam", slug: "ao-polo-nam", path: "thoi_trang_nam.ao_nam.ao_polo", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[5], name: "Áo sơ mi công sở nam", slug: "ao-so-mi-cong-so-nam", path: "thoi_trang_nam.ao_nam.ao_so_mi_cong_so", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[6], name: "Áo sơ mi casual nam", slug: "ao-so-mi-casual-nam", path: "thoi_trang_nam.ao_nam.ao_so_mi_casual", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[7], name: "Áo hoodie nam", slug: "ao-hoodie-nam", path: "thoi_trang_nam.ao_nam.ao_hoodie", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[8], name: "Áo sweater nam", slug: "ao-sweater-nam", path: "thoi_trang_nam.ao_nam.ao_sweater", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[9], name: "Áo khoác bomber nam", slug: "ao-khoac-bomber-nam", path: "thoi_trang_nam.ao_nam.ao_khoac_bomber", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[10], name: "Áo khoác denim nam", slug: "ao-khoac-denim-nam", path: "thoi_trang_nam.ao_nam.ao_khoac_denim", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[11], name: "Áo blazer nam", slug: "ao-blazer-nam", path: "thoi_trang_nam.ao_nam.ao_blazer", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[12], name: "Áo tanktop nam", slug: "ao-tanktop-nam", path: "thoi_trang_nam.ao_nam.ao_tanktop", level: 3, isActive: true, productType: productTypeShirt, gender: genderMen},
	{id: seed.CategoryIDs[13], name: "Quần nam", slug: "quan-nam", path: "thoi_trang_nam.quan_nam", level: 2, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[14], name: "Quần jeans slim nam", slug: "quan-jeans-slim-nam", path: "thoi_trang_nam.quan_nam.quan_jeans_slim", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[15], name: "Quần jeans straight nam", slug: "quan-jeans-straight-nam", path: "thoi_trang_nam.quan_nam.quan_jeans_straight", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[16], name: "Quần kaki nam", slug: "quan-kaki-nam", path: "thoi_trang_nam.quan_nam.quan_kaki", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[17], name: "Quần tây nam", slug: "quan-tay-nam", path: "thoi_trang_nam.quan_nam.quan_tay", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[18], name: "Quần short nam", slug: "quan-short-nam", path: "thoi_trang_nam.quan_nam.quan_short", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[19], name: "Quần jogger nam", slug: "quan-jogger-nam", path: "thoi_trang_nam.quan_nam.quan_jogger", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[20], name: "Quần cargo nam", slug: "quan-cargo-nam", path: "thoi_trang_nam.quan_nam.quan_cargo", level: 3, isActive: true, productType: productTypePants, gender: genderMen},
	{id: seed.CategoryIDs[21], name: "Quần linen nam", slug: "quan-linen-nam", path: "thoi_trang_nam.quan_nam.quan_linen", level: 3, isActive: true, productType: productTypePants, gender: genderMen},

	{id: seed.CategoryIDs[22], name: "Thời trang Nữ", slug: "thoi-trang-nu", path: "thoi_trang_nu", level: 1, isActive: true, gender: genderWomen},
	{id: seed.CategoryIDs[23], name: "Áo nữ", slug: "ao-nu", path: "thoi_trang_nu.ao_nu", level: 2, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[24], name: "Áo thun basic nữ", slug: "ao-thun-basic-nu", path: "thoi_trang_nu.ao_nu.ao_thun_basic", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[25], name: "Áo croptop nữ", slug: "ao-croptop-nu", path: "thoi_trang_nu.ao_nu.ao_croptop", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[26], name: "Áo kiểu công sở nữ", slug: "ao-kieu-cong-so-nu", path: "thoi_trang_nu.ao_nu.ao_kieu_cong_so", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[27], name: "Áo sơ mi nữ", slug: "ao-so-mi-nu", path: "thoi_trang_nu.ao_nu.ao_so_mi", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[28], name: "Áo blouse nữ", slug: "ao-blouse-nu", path: "thoi_trang_nu.ao_nu.ao_blouse", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[29], name: "Áo cardigan nữ", slug: "ao-cardigan-nu", path: "thoi_trang_nu.ao_nu.ao_cardigan", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[30], name: "Áo hoodie nữ", slug: "ao-hoodie-nu", path: "thoi_trang_nu.ao_nu.ao_hoodie", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[31], name: "Áo khoác bomber nữ", slug: "ao-khoac-bomber-nu", path: "thoi_trang_nu.ao_nu.ao_khoac_bomber", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[32], name: "Áo blazer nữ", slug: "ao-blazer-nu", path: "thoi_trang_nu.ao_nu.ao_blazer", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[33], name: "Áo hai dây nữ", slug: "ao-hai-day-nu", path: "thoi_trang_nu.ao_nu.ao_hai_day", level: 3, isActive: true, productType: productTypeShirt, gender: genderWomen},
	{id: seed.CategoryIDs[34], name: "Quần nữ", slug: "quan-nu", path: "thoi_trang_nu.quan_nu", level: 2, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[35], name: "Quần jeans skinny nữ", slug: "quan-jeans-skinny-nu", path: "thoi_trang_nu.quan_nu.quan_jeans_skinny", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[36], name: "Quần jeans wide leg nữ", slug: "quan-jeans-wide-leg-nu", path: "thoi_trang_nu.quan_nu.quan_jeans_wide_leg", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[37], name: "Quần tây công sở nữ", slug: "quan-tay-cong-so-nu", path: "thoi_trang_nu.quan_nu.quan_tay_cong_so", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[38], name: "Quần culottes nữ", slug: "quan-culottes-nu", path: "thoi_trang_nu.quan_nu.quan_culottes", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[39], name: "Quần short nữ", slug: "quan-short-nu", path: "thoi_trang_nu.quan_nu.quan_short", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[40], name: "Quần jogger nữ", slug: "quan-jogger-nu", path: "thoi_trang_nu.quan_nu.quan_jogger", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[41], name: "Quần cargo nữ", slug: "quan-cargo-nu", path: "thoi_trang_nu.quan_nu.quan_cargo", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},
	{id: seed.CategoryIDs[42], name: "Quần legging nữ", slug: "quan-legging-nu", path: "thoi_trang_nu.quan_nu.quan_legging", level: 3, isActive: true, productType: productTypePants, gender: genderWomen},

	{id: seed.CategoryIDs[43], name: "Thời trang Unisex", slug: "thoi-trang-unisex", path: "thoi_trang_unisex", level: 1, isActive: true, gender: genderUnisex},
	{id: seed.CategoryIDs[44], name: "Áo unisex", slug: "ao-unisex", path: "thoi_trang_unisex.ao_unisex", level: 2, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[45], name: "Áo thun basic unisex", slug: "ao-thun-basic-unisex", path: "thoi_trang_unisex.ao_unisex.ao_thun_basic", level: 3, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[46], name: "Áo thun oversize unisex", slug: "ao-thun-oversize-unisex", path: "thoi_trang_unisex.ao_unisex.ao_thun_oversize", level: 3, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[47], name: "Áo hoodie unisex", slug: "ao-hoodie-unisex", path: "thoi_trang_unisex.ao_unisex.ao_hoodie", level: 3, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[48], name: "Áo sweater unisex", slug: "ao-sweater-unisex", path: "thoi_trang_unisex.ao_unisex.ao_sweater", level: 3, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[49], name: "Áo khoác unisex", slug: "ao-khoac-unisex", path: "thoi_trang_unisex.ao_unisex.ao_khoac", level: 3, isActive: true, productType: productTypeShirt, gender: genderUnisex},
	{id: seed.CategoryIDs[50], name: "Quần unisex", slug: "quan-unisex", path: "thoi_trang_unisex.quan_unisex", level: 2, isActive: true, productType: productTypePants, gender: genderUnisex},
	{id: seed.CategoryIDs[51], name: "Quần jogger unisex", slug: "quan-jogger-unisex", path: "thoi_trang_unisex.quan_unisex.quan_jogger", level: 3, isActive: true, productType: productTypePants, gender: genderUnisex},
	{id: seed.CategoryIDs[52], name: "Quần cargo unisex", slug: "quan-cargo-unisex", path: "thoi_trang_unisex.quan_unisex.quan_cargo", level: 3, isActive: true, productType: productTypePants, gender: genderUnisex},
	{id: seed.CategoryIDs[53], name: "Quần short unisex", slug: "quan-short-unisex", path: "thoi_trang_unisex.quan_unisex.quan_short", level: 3, isActive: true, productType: productTypePants, gender: genderUnisex},
	{id: seed.CategoryIDs[54], name: "Quần jeans unisex", slug: "quan-jeans-unisex", path: "thoi_trang_unisex.quan_unisex.quan_jeans", level: 3, isActive: true, productType: productTypePants, gender: genderUnisex},
	{id: seed.CategoryIDs[55], name: "Quần nỉ unisex", slug: "quan-ni-unisex", path: "thoi_trang_unisex.quan_unisex.quan_ni", level: 3, isActive: true, productType: productTypePants, gender: genderUnisex},
}
var fashionTags = []tagSeed{
	{id: seed.TagIDs[0], name: "Bộ sưu tập Hè", slug: "bst-he", description: "Trang phục mùa hè", icon: "sun", color: "#fbbf24", isActive: true},
	{id: seed.TagIDs[1], name: "Bộ sưu tập Đông", slug: "bst-dong", description: "Trang phục mùa đông", icon: "snowflake", color: "#38bdf8", isActive: true},
	{id: seed.TagIDs[2], name: "Hàng Mới Về", slug: "new-arrival", description: "Sản phẩm vừa lên kệ", icon: "sparkles", color: "#0ea5e9", isActive: true},
	{id: seed.TagIDs[3], name: "Best Seller", slug: "best-seller", description: "Bán chạy nhất", icon: "flame", color: "#f97316", isActive: true},
	{id: seed.TagIDs[4], name: "Oversize", slug: "oversize", description: "Form rộng thoải mái", icon: "maximize", color: "#a855f7", isActive: true},
	{id: seed.TagIDs[5], name: "Slim Fit", slug: "slim-fit", description: "Form ôm gọn", icon: "minimize", color: "#10b981", isActive: true},
	{id: seed.TagIDs[6], name: "Regular Fit", slug: "regular-fit", description: "Form tiêu chuẩn dễ mặc", icon: "shirt", color: "#64748b", isActive: true},
	{id: seed.TagIDs[7], name: "Unisex", slug: "unisex", description: "Mọi giới tính", icon: "users", color: "#64748b", isActive: true},
	{id: seed.TagIDs[8], name: "Local Brand", slug: "local-brand", description: "Thương hiệu trong nước", icon: "award", color: "#ef4444", isActive: true},
	{id: seed.TagIDs[9], name: "Eco Friendly", slug: "eco-friendly", description: "Thân thiện môi trường", icon: "leaf", color: "#22c55e", isActive: true},
	{id: seed.TagIDs[10], name: "Công Sở", slug: "cong-so", description: "Phù hợp đi làm", icon: "briefcase", color: "#334155", isActive: true},
	{id: seed.TagIDs[11], name: "Dạo Phố", slug: "dao-pho", description: "Phong cách đi chơi hằng ngày", icon: "map", color: "#14b8a6", isActive: true},
	{id: seed.TagIDs[12], name: "Basic", slug: "basic", description: "Dễ phối đồ", icon: "circle", color: "#6b7280", isActive: true},
	{id: seed.TagIDs[13], name: "Premium", slug: "premium", description: "Chất liệu và hoàn thiện cao cấp", icon: "gem", color: "#8b5cf6", isActive: true},
	{id: seed.TagIDs[14], name: "Clearance", slug: "clearance", description: "Xả kho giảm giá", icon: "tag", color: "#e11d48", isActive: true},
}

func GetSeedData() seedData {
	now := time.Now().UTC()
	rng := rand.New(rand.NewSource(seedRandomSource))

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
		stockMovements:    buildStockMovements(variants),
		flashSales:        buildFlashSales(now, variants),
		bulkDiscountTiers: buildBulkDiscountTiers(categories, products),
	}
}

func buildProductsAndVariants(rng *rand.Rand, categories []categorySeed, tags []tagSeed) ([]productSeed, []variantSeed) {
	var products []productSeed
	var variants []variantSeed

	leafCategories := filterCategoriesByLevel(categories, leafCategoryLevel)
	variantCounts := distributeVariantCounts(rng)
	allCombos := buildVariantCombos(colors, sizes)

	if totalProducts > len(seed.ProductIDs) {
		log.Fatalf("totalProducts must be <= seed.ProductIDs length")
	}

	if totalVariants > len(seed.VariantIDs) {
		log.Fatalf("totalVariants must be <= seed.VariantIDs length")
	}

	for productIndex := 0; productIndex < totalProducts; productIndex++ {
		productID := seed.ProductIDs[productIndex]
		category := pickProductCategory(rng, leafCategories, productIndex)
		material := randomMaterial(rng, category.productType)
		style := randomStyle(rng, category.productType)
		basePrice := generateBasePrice(rng, category.productType)
		productName := fmt.Sprintf("%s %s MS%03d", category.name, style, productIndex+1)

		product := productSeed{
			id:          productID,
			categoryID:  category.id,
			name:        productName,
			slug:        fmt.Sprintf("%s-ms%03d", category.slug, productIndex+1),
			description: buildProductDescription(category, material, style),
			basePrice:   basePrice,
			attributes: mustJSON(map[string]any{
				"material":    material,
				"brand":       defaultProductBrand,
				"gender":      category.gender,
				"productType": productTypeLabel(category.productType),
				"style":       style,
			}),
			isActive: true,
			tagIDs:   randomUniqueTagIDs(rng, tags),
		}

		productVariants := buildVariantsForProduct(rng, product, productIndex, len(variants), variantCounts[productIndex], allCombos)
		product.images = productImageUrls(productIndex)

		products = append(products, product)
		variants = append(variants, productVariants...)
	}

	return products, variants
}

func buildVariantsForProduct(
	rng *rand.Rand,
	product productSeed,
	productIndex int,
	variantStartIndex int,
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

		variantID := seed.VariantIDs[variantStartIndex+variantIndex]
		sku := fmt.Sprintf("SKU-%03d-%s-%s", productIndex+1, skuPart(color), skuPart(size))

		variants = append(variants, variantSeed{
			id:        variantID,
			productID: product.id,
			sku:       sku,
			name:      fmt.Sprintf("Màu %s - Size %s", color, size),
			price:     product.basePrice + priceDiff,
			images:    variantImageUrls(variantStartIndex + variantIndex),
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
			id:        seed.ReviewIDs[0],
			productID: pickProduct(products, reviewProductIndexA).id,
			userID:    seed.UserNormalID,
			orderID:   seed.OrderIDs[0],
			rating:    5,
			comment:   "Chất vải đẹp, mặc thoáng và đúng mô tả.",
			images:    []string{},
			approved:  true,
		},
		{
			id:        seed.ReviewIDs[1],
			productID: pickProduct(products, reviewProductIndexB).id,
			userID:    seed.UserNormalID,
			orderID:   seed.OrderIDs[1],
			rating:    4,
			comment:   "Form đẹp, giao hàng nhanh, đóng gói cẩn thận.",
			images:    []string{},
			approved:  true,
		},
		{
			id:        seed.ReviewIDs[2],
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
	menTShirtCategoryID := mustCategoryID(categories, categorySlugMenTShirtBasic)
	womenBlouseCategoryID := mustCategoryID(categories, categorySlugWomenOfficeBlouse)

	return []promotionSeed{
		{
			id:                seed.PromotionIDs[0],
			name:              "Giảm 10% áo thun nam",
			description:       "Ưu đãi cho nhóm áo thun basic nam",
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
			id:             seed.PromotionIDs[1],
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
			id:                seed.PromotionIDs[2],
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
			productIDs: []uuid.UUID{
				pickProduct(products, promotionProductIndexA).id,
				pickProduct(products, promotionProductIndexB).id,
				pickProduct(products, promotionProductIndexC).id,
			},
		},
		{
			id:                seed.PromotionIDs[3],
			name:              "Giảm 12% áo kiểu nữ",
			description:       "Ưu đãi cho nhóm áo kiểu công sở nữ",
			discountType:      discountTypePercentage,
			discountValue:     12,
			targetType:        promotionTargetCategory,
			couponCode:        "AOKIEU12",
			minOrderAmount:    300_000,
			maxDiscountAmount: int64Ptr(250_000),
			usageLimit:        800,
			perUserLimit:      1,
			startDate:         now.Add(-2 * dayDuration),
			endDate:           now.Add(25 * dayDuration),
			isActive:          true,
			categoryIDs:       []uuid.UUID{womenBlouseCategoryID},
		},
	}
}

func buildStockMovements(variants []variantSeed) []stockMovementSeed {
	stockMovements := make([]stockMovementSeed, 0, len(variants))

	if len(variants) > len(seed.StockMovementIDs) {
		log.Fatalf("len(variants)=%d exceeds seed.StockMovementIDs=%d", len(variants), len(seed.StockMovementIDs))
	}

	for i, variant := range variants {
		stockMovements = append(stockMovements, stockMovementSeed{
			id:                  seed.StockMovementIDs[i],
			variantID:           variant.id,
			movementType:        stockMovementTypeRestock,
			delta:               variant.stock,
			stockBefore:         0,
			stockAfter:          variant.stock,
			reservedStockBefore: 0,
			reservedStockAfter:  0,
			note:                initialStockNote,
		})
	}

	return stockMovements
}

func buildFlashSales(now time.Time, variants []variantSeed) []flashSaleSeed {
	firstVariant := pickVariant(variants, flashSaleVariantIndexA)
	secondVariant := pickVariant(variants, flashSaleVariantIndexB)
	thirdVariant := pickVariant(variants, flashSaleVariantIndexC)

	return []flashSaleSeed{
		{
			id:          seed.FlashSaleIDs[0],
			name:        "Flash Sale cuối tuần",
			description: "Giảm mạnh các sản phẩm thời trang hot",
			startTime:   now.Add(-1 * hourDuration),
			endTime:     now.Add(2 * dayDuration),
			status:      activeStatus,
			isActive:    true,
			items: []flashSaleItemSeed{
				buildFlashSaleItem(0, firstVariant, firstFlashSaleDiscountPercent, firstFlashSaleStockLimit),
				buildFlashSaleItem(1, secondVariant, secondFlashSaleDiscountPercent, secondFlashSaleStockLimit),
			},
		},
		{
			id:          seed.FlashSaleIDs[1],
			name:        "Flash Sale tháng sau",
			description: "Chương trình ưu đãi sắp diễn ra",
			startTime:   now.Add(10 * dayDuration),
			endTime:     now.Add(12 * dayDuration),
			status:      scheduledStatus,
			isActive:    true,
			items: []flashSaleItemSeed{
				buildFlashSaleItem(2, thirdVariant, thirdFlashSaleDiscountPercent, thirdFlashSaleStockLimit),
			},
		},
	}
}

func buildBulkDiscountTiers(categories []categorySeed, products []productSeed) []bulkDiscountTierSeed {
	productID := pickProduct(products, bulkDiscountProductIndex).id
	menJeansCategoryID := mustCategoryID(categories, categorySlugMenJeansSlim)
	womenOfficePantsCategoryID := mustCategoryID(categories, categorySlugWomenOfficePants)

	return []bulkDiscountTierSeed{
		{
			id:            seed.BulkDiscountTierIDs[0],
			productID:     uuidPtr(productID),
			minQuantity:   3,
			discountType:  discountTypePercentage,
			discountValue: 5,
			isActive:      true,
		},
		{
			id:            seed.BulkDiscountTierIDs[1],
			productID:     uuidPtr(productID),
			minQuantity:   5,
			discountType:  discountTypePercentage,
			discountValue: 10,
			isActive:      true,
		},
		{
			id:            seed.BulkDiscountTierIDs[2],
			categoryID:    uuidPtr(menJeansCategoryID),
			minQuantity:   2,
			discountType:  discountTypeFixedAmount,
			discountValue: 50_000,
			isActive:      true,
		},
		{
			id:            seed.BulkDiscountTierIDs[3],
			categoryID:    uuidPtr(womenOfficePantsCategoryID),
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
	seedStockMovements(ctx, pool, data.stockMovements)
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
			INSERT INTO reviews (id, product_id, user_id, order_id, rating, comment, images, is_approved)
			VALUES ($1, $2, $3, $4, $5, $6, $7::TEXT[], $8)`,
			review.id,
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

func seedStockMovements(ctx context.Context, pool *pgxpool.Pool, stockMovements []stockMovementSeed) {
	log.Println("Seeding stock movements...")

	for _, stockMovement := range stockMovements {
		mustExec(ctx, pool, `
			INSERT INTO stock_movements (
				id,
				variant_id,
				type,
				delta,
				stock_before,
				stock_after,
				reserved_stock_before,
				reserved_stock_after,
				note
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			stockMovement.id,
			stockMovement.variantID,
			stockMovement.movementType,
			stockMovement.delta,
			stockMovement.stockBefore,
			stockMovement.stockAfter,
			stockMovement.reservedStockBefore,
			stockMovement.reservedStockAfter,
			stockMovement.note,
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
				INSERT INTO flash_sale_items (id, flash_sale_id, variant_id, flash_price, original_price, stock_limit)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				item.id,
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
				id,
				product_id,
				category_id,
				min_quantity,
				discount_type,
				discount_value,
				is_active
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			tier.id,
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

func pickProductCategory(rng *rand.Rand, categories []categorySeed, productIndex int) categorySeed {
	if productIndex < len(categories) {
		return categories[productIndex]
	}

	return categories[rng.Intn(len(categories))]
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

func randomMaterial(rng *rand.Rand, productType string) string {
	materials := shirtMaterials
	if productType == productTypePants {
		materials = pantsMaterials
	}

	return materials[rng.Intn(len(materials))]
}

func randomStyle(rng *rand.Rand, productType string) string {
	styles := shirtStyles
	if productType == productTypePants {
		styles = pantsStyles
	}

	return styles[rng.Intn(len(styles))]
}

func generateBasePrice(rng *rand.Rand, productType string) int64 {
	if productType == productTypePants {
		priceMultiplier := rng.Intn(pantsPriceMultiplierRange) + pantsMinPriceMultiplier
		return int64(priceMultiplier) * productPriceStep
	}

	priceMultiplier := rng.Intn(shirtPriceMultiplierRange) + shirtMinPriceMultiplier
	return int64(priceMultiplier) * productPriceStep
}

func buildProductDescription(category categorySeed, material string, style string) string {
	return fmt.Sprintf(
		"%s phong cách %s, chất liệu %s cao cấp, dễ phối đồ và phù hợp sử dụng hằng ngày.",
		category.name,
		style,
		material,
	)
}

func productTypeLabel(productType string) string {
	if productType == productTypePants {
		return "Quần"
	}

	return "Áo"
}

func productImageUrls(productIndex int) []string {
	images := make([]string, 0, productImageCountPerProduct)
	for i := 0; i < productImageCountPerProduct; i++ {
		offset := (productIndex*productImageCountPerProduct + i) % productImageIndexCount
		images = append(images, cloudinaryImageURL(productImageIndexStart+offset))
	}

	return images
}

func variantImageUrls(globalVariantIndex int) []string {
	offset := globalVariantIndex % variantImageIndexCount
	url := cloudinaryImageURL(variantImageIndexStart + offset)

	images := make([]string, variantImageCountPerVariant)
	for i := range images {
		images[i] = url
	}

	return images
}

func cloudinaryImageURL(index int) string {
	return fmt.Sprintf("%s/%05d-anh-quan-ao.jpg", cloudinaryImageBaseURL, index)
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

func buildFlashSaleItem(index int, variant variantSeed, discountPercent int64, stockLimit int64) flashSaleItemSeed {
	return flashSaleItemSeed{
		id:            seed.FlashSaleItemIDs[index],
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

func int64Ptr(value int64) *int64 {
	return &value
}

func uuidPtr(value uuid.UUID) *uuid.UUID {
	return &value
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
