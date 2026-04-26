package main

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type permissionSeed struct {
	name        string
	description string
	path        string
	method      string
	module      string
}

// permissionIDsByName is populated by seedPermissions and consumed by seedRolePermissions.
var permissionIDsByName = make(map[string]uuid.UUID)

var permissions = []permissionSeed{
	// ── Auth (6) ─────────────────────────────────────────────────────────
	{"auth:sign-in", "Đăng nhập", "/auth.v1.AuthService/SignIn", "unary", "auth"},
	{"auth:sign-up", "Đăng ký", "/auth.v1.AuthService/SignUp", "unary", "auth"},
	{"auth:sign-out", "Đăng xuất", "/auth.v1.AuthService/SignOut", "unary", "auth"},
	{"auth:refresh-token", "Làm mới token", "/auth.v1.AuthService/RefreshToken", "unary", "auth"},
	{"auth:change-password", "Đổi mật khẩu", "/auth.v1.AuthService/ChangePassword", "unary", "auth"},
	{"auth:send-sign-up-otp", "Gửi OTP đăng ký", "/auth.v1.AuthService/SendSignUpOtp", "unary", "auth"},

	// ── User (3) ─────────────────────────────────────────────────────────
	{"user:get-me", "Xem thông tin cá nhân", "/auth.v1.UserService/GetMe", "unary", "auth"},
	{"user:update-me", "Cập nhật thông tin cá nhân", "/auth.v1.UserService/UpdateMe", "unary", "auth"},
	{"user:upload-avatar", "Tải lên ảnh đại diện", "/auth.v1.UserService/UploadAvatar", "unary", "auth"},

	// ── Wishlist (3) ─────────────────────────────────────────────────────
	{"wishlist:get", "Xem danh sách yêu thích", "/auth.v1.WishlistService/GetWishlist", "unary", "auth"},
	{"wishlist:add", "Thêm vào yêu thích", "/auth.v1.WishlistService/AddToWishlist", "unary", "auth"},
	{"wishlist:remove", "Xoá khỏi yêu thích", "/auth.v1.WishlistService/RemoveFromWishlist", "unary", "auth"},

	// ── Address (8) ──────────────────────────────────────────────────────
	{"address:get-all-provinces", "Lấy danh sách tỉnh/thành", "/address.v1.AddressService/GetAllProvinces", "unary", "address"},
	{"address:get-districts", "Lấy quận/huyện theo tỉnh", "/address.v1.AddressService/GetDistrictsByProvinceCode", "unary", "address"},
	{"address:get-wards", "Lấy phường/xã theo quận", "/address.v1.AddressService/GetWardsByDistrictCode", "unary", "address"},
	{"address:get-provider-location", "Lấy mã vị trí nhà vận chuyển", "/address.v1.AddressService/GetProviderLocationCode", "unary", "address"},
	{"address:create", "Tạo địa chỉ", "/address.v1.AddressService/CreateAddress", "unary", "address"},
	{"address:get", "Xem địa chỉ", "/address.v1.AddressService/GetAddresses", "unary", "address"},
	{"address:update", "Cập nhật địa chỉ", "/address.v1.AddressService/UpdateAddress", "unary", "address"},
	{"address:delete", "Xoá địa chỉ", "/address.v1.AddressService/DeleteAddress", "unary", "address"},

	// ── Cart (6) ─────────────────────────────────────────────────────────
	{"cart:add", "Thêm vào giỏ hàng", "/cart.v1.CartService/AddToCart", "unary", "cart"},
	{"cart:get", "Xem giỏ hàng", "/cart.v1.CartService/GetCart", "unary", "cart"},
	{"cart:get-all", "Xem tất cả giỏ hàng", "/cart.v1.CartService/GetAllCarts", "unary", "cart"},
	{"cart:update-item", "Cập nhật sản phẩm trong giỏ", "/cart.v1.CartService/UpdateCartItem", "unary", "cart"},
	{"cart:remove", "Xoá sản phẩm khỏi giỏ", "/cart.v1.CartService/RemoveFromCart", "unary", "cart"},
	{"cart:clear", "Xoá toàn bộ giỏ hàng", "/cart.v1.CartService/ClearCart", "unary", "cart"},

	// ── Product (7) ──────────────────────────────────────────────────────
	{"product:create", "Tạo sản phẩm", "/product.v1.ProductService/CreateProduct", "unary", "product"},
	{"product:get-all", "Xem danh sách sản phẩm", "/product.v1.ProductService/GetAllProducts", "unary", "product"},
	{"product:get-by-id", "Xem sản phẩm theo ID", "/product.v1.ProductService/GetProductById", "unary", "product"},
	{"product:get-by-slug", "Xem sản phẩm theo slug", "/product.v1.ProductService/GetProductBySlug", "unary", "product"},
	{"product:update", "Cập nhật sản phẩm", "/product.v1.ProductService/UpdateProduct", "unary", "product"},
	{"product:delete", "Xoá sản phẩm", "/product.v1.ProductService/DeleteProduct", "unary", "product"},
	{"product:get-by-ids", "Xem nhiều sản phẩm theo IDs", "/product.v1.ProductService/GetProductsByIds", "unary", "product"},

	// ── Category (6) ─────────────────────────────────────────────────────
	{"category:create", "Tạo danh mục", "/product.v1.CategoryService/CreateCategory", "unary", "product"},
	{"category:get-by-id", "Xem danh mục theo ID", "/product.v1.CategoryService/GetCategoryById", "unary", "product"},
	{"category:get-by-slug", "Xem danh mục theo slug", "/product.v1.CategoryService/GetCategoryBySlug", "unary", "product"},
	{"category:list", "Xem danh sách danh mục", "/product.v1.CategoryService/ListCategories", "unary", "product"},
	{"category:update", "Cập nhật danh mục", "/product.v1.CategoryService/UpdateCategory", "unary", "product"},
	{"category:delete", "Xoá danh mục", "/product.v1.CategoryService/DeleteCategory", "unary", "product"},

	// ── Variant (7) ──────────────────────────────────────────────────────
	{"variant:create", "Tạo biến thể", "/product.v1.VariantService/CreateVariant", "unary", "product"},
	{"variant:get-by-id", "Xem biến thể theo ID", "/product.v1.VariantService/GetVariantById", "unary", "product"},
	{"variant:get-by-sku", "Xem biến thể theo Sku", "/product.v1.VariantService/GetVariantBySku", "unary", "product"},
	{"variant:list-by-product", "Xem biến thể theo sản phẩm", "/product.v1.VariantService/ListVariantsByProductId", "unary", "product"},
	{"variant:update", "Cập nhật biến thể", "/product.v1.VariantService/UpdateVariant", "unary", "product"},
	{"variant:delete", "Xoá biến thể", "/product.v1.VariantService/DeleteVariant", "unary", "product"},
	{"variant:get-by-ids", "Xem nhiều biến thể theo IDs", "/product.v1.VariantService/GetVariantsByIds", "unary", "product"},

	// ── Tag (9) ──────────────────────────────────────────────────────────
	{"tag:create", "Tạo tag", "/product.v1.TagService/CreateTag", "unary", "product"},
	{"tag:get-by-id", "Xem tag theo ID", "/product.v1.TagService/GetTagById", "unary", "product"},
	{"tag:get-by-slug", "Xem tag theo slug", "/product.v1.TagService/GetTagBySlug", "unary", "product"},
	{"tag:list", "Xem danh sách tag", "/product.v1.TagService/ListTags", "unary", "product"},
	{"tag:update", "Cập nhật tag", "/product.v1.TagService/UpdateTag", "unary", "product"},
	{"tag:delete", "Xoá tag", "/product.v1.TagService/DeleteTag", "unary", "product"},
	{"tag:add-product", "Gắn tag cho sản phẩm", "/product.v1.TagService/AddProductTag", "unary", "product"},
	{"tag:remove-product", "Gỡ tag khỏi sản phẩm", "/product.v1.TagService/RemoveProductTag", "unary", "product"},
	{"tag:list-by-product", "Xem tag theo sản phẩm", "/product.v1.TagService/ListTagsByProductId", "unary", "product"},

	// ── Review (6) ───────────────────────────────────────────────────────
	{"review:create", "Tạo đánh giá", "/product.v1.ReviewService/CreateReview", "unary", "product"},
	{"review:get-by-id", "Xem đánh giá theo ID", "/product.v1.ReviewService/GetReviewById", "unary", "product"},
	{"review:list-by-product", "Xem đánh giá theo sản phẩm", "/product.v1.ReviewService/ListReviewsByProductId", "unary", "product"},
	{"review:get-rating-stats", "Xem thống kê đánh giá", "/product.v1.ReviewService/GetProductRatingStats", "unary", "product"},
	{"review:approve", "Duyệt đánh giá", "/product.v1.ReviewService/ApproveReview", "unary", "product"},
	{"review:delete", "Xoá đánh giá", "/product.v1.ReviewService/DeleteReview", "unary", "product"},

	// ── Order (13) ───────────────────────────────────────────────────────
	{"order:create", "Tạo đơn hàng", "/order.v1.OrderService/CreateOrder", "unary", "order"},
	{"order:create-exchange", "Tạo đơn đổi hàng", "/order.v1.OrderService/CreateExchangeOrder", "unary", "order"},
	{"order:create-return", "Tạo đơn trả hàng", "/order.v1.OrderService/CreateReturnOrder", "unary", "order"},
	{"order:get", "Xem đơn hàng", "/order.v1.OrderService/GetOrder", "unary", "order"},
	{"order:get-relations", "Xem quan hệ đơn hàng", "/order.v1.OrderService/GetOrderRelationsByOrderId", "unary", "order"},
	{"order:list-my", "Xem đơn hàng của tôi", "/order.v1.OrderService/ListMyOrders", "unary", "order"},
	{"order:cancel", "Huỷ đơn hàng", "/order.v1.OrderService/CancelOrder", "unary", "order"},
	{"order-mgmt:get", "Quản lý: xem đơn hàng", "/order.v1.OrderManagementService/GetOrder", "unary", "order"},
	{"order-mgmt:get-relations", "Quản lý: xem quan hệ đơn hàng", "/order.v1.OrderManagementService/GetOrderRelationsByOrderId", "unary", "order"},
	{"order-mgmt:list", "Quản lý: xem danh sách đơn hàng", "/order.v1.OrderManagementService/ListOrders", "unary", "order"},
	{"order-mgmt:update-status", "Quản lý: cập nhật trạng thái đơn", "/order.v1.OrderManagementService/UpdateOrderStatus", "unary", "order"},
	{"order-mgmt:soft-delete", "Quản lý: xoá mềm đơn hàng", "/order.v1.OrderManagementService/SoftDeleteOrder", "unary", "order"},
	{"order-mgmt:restore", "Quản lý: khôi phục đơn hàng", "/order.v1.OrderManagementService/RestoreOrder", "unary", "order"},

	// ── Payment (10) ─────────────────────────────────────────────────────
	{"payment:get-by-order", "Xem thanh toán theo đơn", "/order.v1.PaymentService/GetPaymentByOrderId", "unary", "order"},
	{"payment:retry", "Thử lại thanh toán", "/order.v1.PaymentService/RetryPayment", "unary", "order"},
	{"payment-mgmt:get", "Quản lý: xem thanh toán", "/order.v1.PaymentManagementService/GetPayment", "unary", "order"},
	{"payment-mgmt:get-by-order", "Quản lý: xem thanh toán theo đơn", "/order.v1.PaymentManagementService/GetPaymentByOrderId", "unary", "order"},
	{"payment-mgmt:list", "Quản lý: xem danh sách thanh toán", "/order.v1.PaymentManagementService/ListPayments", "unary", "order"},
	{"payment-mgmt:update-method", "Quản lý: cập nhật phương thức thanh toán", "/order.v1.PaymentManagementService/UpdatePaymentMethod", "unary", "order"},
	{"payment-mgmt:update-status", "Quản lý: cập nhật trạng thái thanh toán", "/order.v1.PaymentManagementService/UpdatePaymentStatus", "unary", "order"},
	{"payment-mgmt:retry", "Quản lý: thử lại thanh toán", "/order.v1.PaymentManagementService/RetryPayment", "unary", "order"},
	{"payment-mgmt:soft-delete", "Quản lý: xoá mềm thanh toán", "/order.v1.PaymentManagementService/SoftDeletePayment", "unary", "order"},
	{"payment-mgmt:restore", "Quản lý: khôi phục thanh toán", "/order.v1.PaymentManagementService/RestorePayment", "unary", "order"},

	// ── Shipment (9) ─────────────────────────────────────────────────────
	{"shipment:get-by-order", "Xem vận chuyển theo đơn", "/order.v1.ShipmentService/GetShipmentByOrderId", "unary", "order"},
	{"shipment-mgmt:get", "Quản lý: xem vận chuyển", "/order.v1.ShipmentManagementService/GetShipment", "unary", "order"},
	{"shipment-mgmt:get-by-order", "Quản lý: xem vận chuyển theo đơn", "/order.v1.ShipmentManagementService/GetShipmentByOrderId", "unary", "order"},
	{"shipment-mgmt:get-by-tracking", "Quản lý: xem theo mã vận đơn", "/order.v1.ShipmentManagementService/GetShipmentByTrackingNumber", "unary", "order"},
	{"shipment-mgmt:list", "Quản lý: xem danh sách vận chuyển", "/order.v1.ShipmentManagementService/ListShipments", "unary", "order"},
	{"shipment-mgmt:update-status", "Quản lý: cập nhật trạng thái vận chuyển", "/order.v1.ShipmentManagementService/UpdateShipmentStatus", "unary", "order"},
	{"shipment-mgmt:update-tracking", "Quản lý: cập nhật thông tin vận đơn", "/order.v1.ShipmentManagementService/UpdateTrackingInfo", "unary", "order"},
	{"shipment-mgmt:soft-delete", "Quản lý: xoá mềm vận chuyển", "/order.v1.ShipmentManagementService/SoftDeleteShipment", "unary", "order"},
	{"shipment-mgmt:restore", "Quản lý: khôi phục vận chuyển", "/order.v1.ShipmentManagementService/RestoreShipment", "unary", "order"},

	// ── Inventory (11) ───────────────────────────────────────────────────
	{"inventory:check-stock", "Kiểm tra tồn kho", "/product.v1.InventoryService/CheckStock", "unary", "product"},
	{"inventory-mgmt:get-stock-info", "Quản lý: xem thông tin tồn kho", "/product.v1.InventoryManagementService/GetStockInfo", "unary", "product"},
	{"inventory-mgmt:update-stock", "Quản lý: cập nhật tồn kho", "/product.v1.InventoryManagementService/UpdateStock", "unary", "product"},
	{"inventory-mgmt:set-low-stock-threshold", "Quản lý: đặt ngưỡng tồn kho thấp", "/product.v1.InventoryManagementService/SetLowStockThreshold", "unary", "product"},
	{"inventory-mgmt:set-allow-pre-order", "Quản lý: cài đặt cho phép đặt trước", "/product.v1.InventoryManagementService/SetAllowPreOrder", "unary", "product"},
	{"inventory-mgmt:list-low-stock", "Quản lý: xem danh sách tồn kho thấp", "/product.v1.InventoryManagementService/ListLowStockVariants", "unary", "product"},
	{"inventory-mgmt:get-movements", "Quản lý: xem lịch sử biến động kho", "/product.v1.InventoryManagementService/GetStockMovements", "unary", "product"},
	{"inventory-mgmt:reserve", "Quản lý: giữ hàng", "/product.v1.InventoryManagementService/ReserveStock", "unary", "product"},
	{"inventory-mgmt:release", "Quản lý: giải phóng hàng giữ", "/product.v1.InventoryManagementService/ReleaseStock", "unary", "product"},
	{"inventory-mgmt:deduct", "Quản lý: trừ hàng tồn kho", "/product.v1.InventoryManagementService/DeductStock", "unary", "product"},
	{"inventory-mgmt:return", "Quản lý: hoàn trả hàng tồn kho", "/product.v1.InventoryManagementService/ReturnStock", "unary", "product"},

	// ── Image (2) ────────────────────────────────────────────────────────
	{"image:upload", "Tải lên ảnh", "/product.v1.ImageService/UploadImages", "unary", "product"},
	{"image:delete", "Xoá ảnh", "/product.v1.ImageService/DeleteImages", "unary", "product"},
}

func seedPermissions(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding permissions ...")
	for _, p := range permissions {
		id := uuid.Must(uuid.NewV7())
		permissionIDsByName[p.name] = id
		_, err := pool.Exec(ctx, `
			INSERT INTO permissions (id, name, description, path, method, module)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			id, p.name, p.description, p.path, p.method, p.module,
		)
		if err != nil {
			log.Printf("WARN: insert permission %s: %v", p.name, err)
		}
	}
	log.Printf("Seeded %d permissions", len(permissions))
}
