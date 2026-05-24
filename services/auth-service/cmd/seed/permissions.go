package main

import (
	"context"
	"log"

	"github.com/Baocq711/be-dacn/shared/pkg/seed"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type permissionSeed struct {
	resource    string
	action      string
	name        string
	description string
	isSystem    bool
	isActive    bool
}

// permissionIDsByCode is populated by seedPermissions and consumed by seedRolePermissions.
var permissionIDsByCode = make(map[string]uuid.UUID)

var permissions = []permissionSeed{
	{"auth", "read", "Xem thông tin xác thực", "Cho phép xem dữ liệu liên quan xác thực", true, true},
	{"auth", "update", "Cập nhật xác thực", "Cho phép đổi mật khẩu hoặc cập nhật thông tin xác thực", true, true},

	{"user", "read", "Xem người dùng", "Cho phép xem thông tin người dùng", true, true},
	{"user", "list", "Danh sách người dùng", "Cho phép xem danh sách người dùng", true, true},
	{"user", "create", "Tạo người dùng", "Cho phép admin tạo tài khoản người dùng mới", true, true},
	{"user", "update", "Cập nhật người dùng", "Cho phép cập nhật thông tin người dùng", true, true},
	{"user", "delete", "Xoá người dùng", "Cho phép xoá mềm người dùng", true, true},
	{"user", "assign_role", "Gán role cho người dùng", "Cho phép gán role cho người dùng", true, true},

	{"role", "create", "Tạo role", "Cho phép tạo role", true, true},
	{"role", "read", "Xem role", "Cho phép xem chi tiết role", true, true},
	{"role", "list", "Danh sách role", "Cho phép xem danh sách role", true, true},
	{"role", "update", "Cập nhật role", "Cho phép cập nhật role", true, true},
	{"role", "delete", "Xoá role", "Cho phép xoá mềm role", true, true},
	{"role", "restore", "Khôi phục role", "Cho phép khôi phục role", true, true},
	{"role", "replace_permissions", "Cập nhật quyền của role", "Cho phép thay thế toàn bộ permission của role", true, true},
	{"role", "list_users", "Danh sách người dùng theo role", "Cho phép xem danh sách người dùng thuộc một role", true, true},

	{"permission", "create", "Tạo permission", "Cho phép tạo permission", true, true},
	{"permission", "read", "Xem permission", "Cho phép xem chi tiết permission", true, true},
	{"permission", "list", "Danh sách permission", "Cho phép xem danh sách permission", true, true},
	{"permission", "update", "Cập nhật permission", "Cho phép cập nhật permission", true, true},
	{"permission", "delete", "Xoá permission", "Cho phép xoá mềm permission", true, true},
	{"permission", "restore", "Khôi phục permission", "Cho phép khôi phục permission", true, true},

	{"wishlist", "read", "Xem wishlist", "Cho phép xem wishlist", true, true},
	{"wishlist", "update", "Cập nhật wishlist", "Cho phép thêm hoặc xoá sản phẩm khỏi wishlist", true, true},

	{"address", "read", "Xem địa chỉ", "Cho phép xem địa chỉ và dữ liệu địa giới", true, true},
	{"address", "create", "Tạo địa chỉ", "Cho phép tạo địa chỉ", true, true},
	{"address", "update", "Cập nhật địa chỉ", "Cho phép cập nhật địa chỉ", true, true},
	{"address", "delete", "Xoá địa chỉ", "Cho phép xoá địa chỉ", true, true},

	{"cart", "read", "Xem giỏ hàng", "Cho phép xem giỏ hàng", true, true},
	{"cart", "update", "Cập nhật giỏ hàng", "Cho phép thêm, sửa, xoá hoặc xoá toàn bộ giỏ hàng", true, true},

	{"product", "create", "Tạo sản phẩm", "Cho phép tạo sản phẩm", true, true},
	{"product", "read", "Xem sản phẩm", "Cho phép xem sản phẩm", true, true},
	{"product", "list", "Danh sách sản phẩm", "Cho phép xem danh sách sản phẩm", true, true},
	{"product", "update", "Cập nhật sản phẩm", "Cho phép cập nhật sản phẩm", true, true},
	{"product", "delete", "Xoá sản phẩm", "Cho phép xoá sản phẩm", true, true},

	{"category", "create", "Tạo danh mục", "Cho phép tạo danh mục", true, true},
	{"category", "read", "Xem danh mục", "Cho phép xem danh mục", true, true},
	{"category", "list", "Danh sách danh mục", "Cho phép xem danh sách danh mục", true, true},
	{"category", "update", "Cập nhật danh mục", "Cho phép cập nhật danh mục", true, true},
	{"category", "delete", "Xoá danh mục", "Cho phép xoá danh mục", true, true},

	{"variant", "create", "Tạo biến thể", "Cho phép tạo biến thể", true, true},
	{"variant", "read", "Xem biến thể", "Cho phép xem biến thể", true, true},
	{"variant", "list", "Danh sách biến thể", "Cho phép xem danh sách biến thể", true, true},
	{"variant", "update", "Cập nhật biến thể", "Cho phép cập nhật biến thể", true, true},
	{"variant", "delete", "Xoá biến thể", "Cho phép xoá biến thể", true, true},

	{"tag", "create", "Tạo tag", "Cho phép tạo tag", true, true},
	{"tag", "read", "Xem tag", "Cho phép xem tag", true, true},
	{"tag", "list", "Danh sách tag", "Cho phép xem danh sách tag", true, true},
	{"tag", "update", "Cập nhật tag", "Cho phép cập nhật tag", true, true},
	{"tag", "delete", "Xoá tag", "Cho phép xoá tag", true, true},
	{"tag", "assign", "Gán tag cho sản phẩm", "Cho phép gán tag vào sản phẩm", true, true},
	{"tag", "unassign", "Gỡ tag khỏi sản phẩm", "Cho phép gỡ tag khỏi sản phẩm", true, true},

	{"review", "create", "Tạo đánh giá", "Cho phép tạo đánh giá", true, true},
	{"review", "read", "Xem đánh giá", "Cho phép xem đánh giá", true, true},
	{"review", "list", "Danh sách đánh giá", "Cho phép xem danh sách đánh giá", true, true},
	{"review", "moderate", "Kiểm duyệt đánh giá", "Cho phép duyệt hoặc từ chối đánh giá", true, true},
	{"review", "delete", "Xoá đánh giá", "Cho phép xoá đánh giá", true, true},
	{"review", "upload_image", "Tải ảnh đánh giá", "Cho phép tải ảnh kèm theo đánh giá", true, true},

	{"order", "create", "Tạo đơn hàng", "Cho phép tạo đơn hàng", true, true},
	{"order", "read", "Xem đơn hàng", "Cho phép xem đơn hàng", true, true},
	{"order", "list", "Danh sách đơn hàng", "Cho phép xem danh sách đơn hàng", true, true},
	{"order", "update_status", "Cập nhật trạng thái đơn", "Cho phép cập nhật trạng thái đơn hàng", true, true},
	{"order", "delete", "Xoá đơn hàng", "Cho phép xoá mềm đơn hàng", true, true},
	{"order", "restore", "Khôi phục đơn hàng", "Cho phép khôi phục đơn hàng", true, true},

	{"payment", "read", "Xem thanh toán", "Cho phép xem thanh toán", true, true},
	{"payment", "list", "Danh sách thanh toán", "Cho phép xem danh sách thanh toán", true, true},
	{"payment", "update_method", "Cập nhật phương thức thanh toán", "Cho phép cập nhật phương thức thanh toán", true, true},
	{"payment", "update_status", "Cập nhật trạng thái thanh toán", "Cho phép cập nhật trạng thái thanh toán", true, true},
	{"payment", "retry", "Thử lại thanh toán", "Cho phép thử lại thanh toán", true, true},
	{"payment", "refund", "Hoàn tiền", "Cho phép hoàn tiền", true, true},
	{"payment", "delete", "Xoá thanh toán", "Cho phép xoá mềm thanh toán", true, true},
	{"payment", "restore", "Khôi phục thanh toán", "Cho phép khôi phục thanh toán", true, true},

	{"shipment", "read", "Xem vận chuyển", "Cho phép xem vận chuyển", true, true},
	{"shipment", "list", "Danh sách vận chuyển", "Cho phép xem danh sách vận chuyển", true, true},
	{"shipment", "update_status", "Cập nhật trạng thái vận chuyển", "Cho phép cập nhật trạng thái vận chuyển", true, true},
	{"shipment", "update", "Cập nhật vận chuyển", "Cho phép cập nhật thông tin vận chuyển", true, true},
	{"shipment", "update_tracking", "Cập nhật mã vận đơn", "Cho phép cập nhật thông tin tracking của vận chuyển", true, true},
	{"shipment", "delete", "Xoá vận chuyển", "Cho phép xoá mềm vận chuyển", true, true},
	{"shipment", "restore", "Khôi phục vận chuyển", "Cho phép khôi phục vận chuyển", true, true},

	{"inventory", "check_stock", "Kiểm tra tồn kho", "Cho phép kiểm tra tồn kho", true, true},
	{"inventory", "read", "Xem tồn kho", "Cho phép xem thông tin tồn kho", true, true},
	{"inventory", "update", "Cập nhật tồn kho", "Cho phép cập nhật tồn kho", true, true},
	{"inventory", "update_stock", "Cập nhật số lượng tồn kho", "Cho phép cập nhật số lượng tồn kho của biến thể", true, true},
	{"inventory", "set_low_stock_threshold", "Đặt ngưỡng tồn thấp", "Cho phép đặt ngưỡng tồn kho thấp", true, true},
	{"inventory", "set_allow_pre_order", "Đặt cho phép đặt trước", "Cho phép cấu hình đặt trước", true, true},
	{"inventory", "reserve", "Giữ hàng", "Cho phép giữ hàng", true, true},
	{"inventory", "release", "Giải phóng hàng giữ", "Cho phép giải phóng hàng giữ", true, true},
	{"inventory", "deduct", "Trừ tồn kho", "Cho phép trừ tồn kho", true, true},
	{"inventory", "return", "Hoàn tồn kho", "Cho phép hoàn tồn kho", true, true},

	{"promotion", "create", "Tạo khuyến mãi", "Cho phép tạo khuyến mãi", true, true},
	{"promotion", "read", "Xem khuyến mãi", "Cho phép xem khuyến mãi", true, true},
	{"promotion", "list", "Danh sách khuyến mãi", "Cho phép xem danh sách khuyến mãi", true, true},
	{"promotion", "update", "Cập nhật khuyến mãi", "Cho phép cập nhật khuyến mãi", true, true},
	{"promotion", "delete", "Xoá khuyến mãi", "Cho phép xoá khuyến mãi", true, true},
	{"promotion", "validate", "Kiểm tra khuyến mãi", "Cho phép kiểm tra mã khuyến mãi", true, true},
	{"promotion", "read_usage_stats", "Xem thống kê sử dụng khuyến mãi", "Cho phép xem thống kê sử dụng khuyến mãi", true, true},

	{"flash_sale", "create", "Tạo flash sale", "Cho phép tạo flash sale", true, true},
	{"flash_sale", "read", "Xem flash sale", "Cho phép xem flash sale", true, true},
	{"flash_sale", "list", "Danh sách flash sale", "Cho phép xem danh sách flash sale", true, true},
	{"flash_sale", "update", "Cập nhật flash sale", "Cho phép cập nhật flash sale", true, true},
	{"flash_sale", "delete", "Xoá flash sale", "Cho phép xoá flash sale", true, true},

	{"bulk_discount", "create", "Tạo bậc giảm giá", "Cho phép tạo bậc giảm giá số lượng", true, true},
	{"bulk_discount", "read", "Xem bậc giảm giá", "Cho phép xem bậc giảm giá số lượng", true, true},
	{"bulk_discount", "list", "Danh sách bậc giảm giá", "Cho phép xem danh sách bậc giảm giá", true, true},
	{"bulk_discount", "update", "Cập nhật bậc giảm giá", "Cho phép cập nhật bậc giảm giá", true, true},
	{"bulk_discount", "delete", "Xoá bậc giảm giá", "Cho phép xoá bậc giảm giá", true, true},

	{"loyalty", "read", "Xem điểm thưởng", "Cho phép xem điểm thưởng", true, true},
	{"loyalty", "list", "Lịch sử điểm thưởng", "Cho phép xem lịch sử điểm thưởng", true, true},
	{"loyalty", "adjust", "Điều chỉnh điểm thưởng", "Cho phép điều chỉnh điểm thưởng", true, true},

	{"image", "upload", "Tải ảnh", "Cho phép tải ảnh", true, true},
	{"image", "delete", "Xoá ảnh", "Cho phép xoá ảnh", true, true},

	{"return", "create", "Tạo yêu cầu trả hàng", "Cho phép tạo yêu cầu trả hàng", true, true},
	{"return", "read", "Xem yêu cầu trả hàng", "Cho phép xem yêu cầu trả hàng", true, true},
	{"return", "cancel", "Huỷ yêu cầu trả hàng", "Cho phép huỷ yêu cầu trả hàng của chính mình", true, true},
	{"return", "list", "Danh sách yêu cầu trả hàng", "Cho phép xem danh sách toàn bộ yêu cầu trả hàng", true, true},
	{"return", "approve", "Duyệt yêu cầu trả hàng", "Cho phép duyệt yêu cầu trả hàng", true, true},
	{"return", "reject", "Từ chối yêu cầu trả hàng", "Cho phép từ chối yêu cầu trả hàng", true, true},
	{"return", "confirm_received", "Xác nhận đã nhận hàng trả", "Cho phép xác nhận đã nhận hàng trả", true, true},
	{"return", "refund", "Hoàn tiền yêu cầu trả hàng", "Cho phép hoàn tiền cho yêu cầu trả hàng", true, true},
}

func permissionCode(resource, action string) string {
	return resource + ":" + action
}

func seedPermissions(ctx context.Context, pool *pgxpool.Pool) {
	log.Println("Seeding permissions ...")
	if len(permissions) > len(seed.PermissionIDs) {
		log.Fatalf("len(permissions)=%d exceeds seed.PermissionIDs=%d", len(permissions), len(seed.PermissionIDs))
	}
	for i, p := range permissions {
		id := seed.PermissionIDs[i]
		code := permissionCode(p.resource, p.action)
		permissionIDsByCode[code] = id
		_, err := pool.Exec(ctx, `
			INSERT INTO permissions (id, resource, action, name, description, is_system, is_active)
			VALUES ($1, $2::TEXT, $3::TEXT, $4, $5, $6, $7)`,
			id, p.resource, p.action, p.name, p.description, p.isSystem, p.isActive,
		)
		if err != nil {
			log.Printf("WARN: insert permission %s: %v", code, err)
		}
	}
	log.Printf("Seeded %d permissions", len(permissions))
}
