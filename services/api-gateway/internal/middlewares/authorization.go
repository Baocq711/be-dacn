package middlewares

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	authv1 "github.com/Baocq711/be-dacn/shared/pb/auth/v1"
	"github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	httpmetadata "github.com/Baocq711/be-dacn/shared/pkg/http/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultPermissionCacheTTL = 5 * time.Minute
	defaultPermissionTimeout  = 5 * time.Second
)

type AuthorizationDependencies struct {
	Redis              *redis.Client
	AuthServiceAddress string
	Logger             *logger.Logger
	CacheTTL           time.Duration
	Timeout            time.Duration
}

type permissionAuthorizer struct {
	redis    *redis.Client
	client   authv1.RoleInternalServiceClient
	logger   *logger.Logger
	cacheTTL time.Duration
	timeout  time.Duration
}

func NewPermissionAuthorization(deps AuthorizationDependencies) gin.HandlerFunc {
	cacheTTL := deps.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultPermissionCacheTTL
	}
	timeout := deps.Timeout
	if timeout <= 0 {
		timeout = defaultPermissionTimeout
	}

	var roleInternalClient authv1.RoleInternalServiceClient
	if deps.AuthServiceAddress != "" {
		conn, err := grpc.NewClient(deps.AuthServiceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil && deps.Logger != nil {
			deps.Logger.Error("Lỗi tạo kết nối RoleInternalService", logger.Attr("error", err))
		}
		if err == nil {
			roleInternalClient = authv1.NewRoleInternalServiceClient(conn)
		}
	}

	a := &permissionAuthorizer{
		redis:    deps.Redis,
		client:   roleInternalClient,
		logger:   deps.Logger,
		cacheTTL: cacheTTL,
		timeout:  timeout,
	}

	httpCfg := http.New().WithComponent("AuthorizationMiddleware")
	return func(c *gin.Context) {
		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

		requiredPermissions, ok := permissionsByRoute[routeKey(c.Request.Method, c.FullPath())]
		if !ok || len(requiredPermissions) == 0 {
			httpErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Route chưa cấu hình permission")
			c.Error(httpErr)
			c.Abort()
			return
		}

		md, ok := httpmetadata.GetRequestMetadata(c.Request.Context())
		if !ok {
			httpErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Không thể lấy metadata từ request")
			c.Error(httpErr)
			c.Abort()
			return
		}
		if md.RoleId == uuid.Nil {
			httpErr := httpCfg.ForbiddenError("Bạn không có quyền thực hiện hành động này").AsWarn().WithLoggerMessage("RoleId không tồn tại trong metadata")
			c.Error(httpErr)
			c.Abort()
			return
		}

		permissions, err := a.getRolePermissions(c.Request.Context(), md.RoleId.String())
		if err != nil {
			httpErr := httpCfg.InternalServerError().AsError().WithLoggerMessage("Không thể lấy permission của role").WithErr(err)
			c.Error(httpErr)
			c.Abort()
			return
		}

		if !hasAllPermissions(permissions, requiredPermissions) {
			httpErr := httpCfg.ForbiddenError("Bạn không có quyền thực hiện hành động này").AsWarn()
			c.Error(httpErr)
			c.Abort()
			return
		}

		c.Next()
	}
}

func (a *permissionAuthorizer) getRolePermissions(ctx context.Context, roleId string) ([]string, error) {
	cacheKey := rolePermissionCacheKey(roleId)
	if a.redis != nil {
		cached, err := a.redis.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			var permissions []string
			if err := json.Unmarshal([]byte(cached), &permissions); err == nil {
				return permissions, nil
			}
		}
		if err != nil && !errors.Is(err, redis.Nil) && a.logger != nil {
			a.logger.Warn("Lỗi đọc cache permission của role", logger.Attr("error", err))
		}
	}

	if a.client == nil {
		return nil, errors.New("role internal client chưa được khởi tạo")
	}

	grpcCtx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	grpcCtx = httpmetadata.AttachOutgoingMetadata(grpcCtx, nil)

	resp, err := a.client.GetRolePermissions(grpcCtx, &authv1.GetRolePermissionsRequest{RoleId: roleId})
	if err != nil {
		return nil, err
	}
	permissions := resp.GetPermissions()

	if a.redis != nil {
		data, err := json.Marshal(permissions)
		if err == nil {
			if err := a.redis.Set(ctx, cacheKey, string(data), a.cacheTTL).Err(); err != nil && a.logger != nil {
				a.logger.Warn("Lỗi ghi cache permission của role", logger.Attr("error", err))
			}
		}
	}

	return permissions, nil
}

func routeKey(method, path string) string {
	return strings.ToUpper(method) + " " + path
}

func rolePermissionCacheKey(roleId string) string {
	return "auth:role_permissions:" + roleId
}

func hasAllPermissions(current []string, required []string) bool {
	permissionSet := make(map[string]struct{}, len(current))
	for _, permission := range current {
		permissionSet[permission] = struct{}{}
	}
	for _, permission := range required {
		if _, ok := permissionSet[permission]; !ok {
			return false
		}
	}
	return true
}

var permissionsByRoute = map[string][]string{
	"POST /api/v1/products":                                {"product:create"},
	"PATCH /api/v1/products/id/:productId":                 {"product:update"},
	"DELETE /api/v1/products/id/:productId":                {"product:delete"},
	"POST /api/v1/categories":                              {"category:create"},
	"PATCH /api/v1/categories/id/:categoryId":              {"category:update"},
	"DELETE /api/v1/categories/id/:categoryId":             {"category:delete"},
	"POST /api/v1/products/id/:productId/variants":         {"variant:create"},
	"POST /api/v1/variants":                                {"variant:create"},
	"PATCH /api/v1/variants/id/:variantId":                 {"variant:update"},
	"DELETE /api/v1/variants/id/:variantId":                {"variant:delete"},
	"GET /api/v1/reviews":                                  {"review:read"},
	"PATCH /api/v1/reviews/id/:reviewId/moderation":        {"review:moderate"},
	"DELETE /api/v1/reviews/id/:reviewId":                  {"review:delete"},
	"POST /api/v1/tags":                                    {"tag:create"},
	"PATCH /api/v1/tags/id/:tagId":                         {"tag:update"},
	"DELETE /api/v1/tags/id/:tagId":                        {"tag:delete"},
	"PUT /api/v1/products/id/:productId/tags/id/:tagId":    {"tag:assign"},
	"DELETE /api/v1/products/id/:productId/tags/id/:tagId": {"tag:unassign"},
	"GET /api/v1/carts/management":                         {"cart:read"},

	"GET /api/v1/orders/management":                       {"order:read"},
	"GET /api/v1/orders/management/id/:orderId":           {"order:read"},
	"GET /api/v1/orders/management/id/:orderId/relations": {"order:read"},
	"PATCH /api/v1/orders/management/id/:orderId/status":  {"order:update_status"},
	"DELETE /api/v1/orders/management/id/:orderId":        {"order:delete"},
	"PATCH /api/v1/orders/management/id/:orderId/restore": {"order:restore"},

	"GET /api/v1/payments/management":                          {"payment:read"},
	"GET /api/v1/payments/management/id/:paymentId":            {"payment:read"},
	"GET /api/v1/payments/management/orders/:orderId":          {"payment:read"},
	"PATCH /api/v1/payments/management/orders/:orderId/method": {"payment:update_method"},
	"PATCH /api/v1/payments/management/id/:paymentId/status":   {"payment:update_status"},
	"POST /api/v1/payments/management/orders/:orderId/retry":   {"payment:retry"},
	"DELETE /api/v1/payments/management/id/:paymentId":         {"payment:delete"},
	"PATCH /api/v1/payments/management/id/:paymentId/restore":  {"payment:restore"},
	"POST /api/v1/payments/management/orders/:orderId/refund":  {"payment:refund"},

	"GET /api/v1/shipments/management":                           {"shipment:read"},
	"GET /api/v1/shipments/management/id/:shipmentId":            {"shipment:read"},
	"GET /api/v1/shipments/management/orders/:orderId":           {"shipment:read"},
	"GET /api/v1/shipments/management/tracking/:trackingNumber":  {"shipment:read"},
	"PATCH /api/v1/shipments/management/id/:shipmentId/status":   {"shipment:update_status"},
	"PATCH /api/v1/shipments/management/id/:shipmentId/tracking": {"shipment:update_tracking"},
	"DELETE /api/v1/shipments/management/id/:shipmentId":         {"shipment:delete"},
	"PATCH /api/v1/shipments/management/id/:shipmentId/restore":  {"shipment:restore"},

	"PATCH /api/v1/inventory/management/variants/:variantId/stock":               {"inventory:update_stock"},
	"PATCH /api/v1/inventory/management/variants/:variantId/low-stock-threshold": {"inventory:set_low_stock_threshold"},
	"PATCH /api/v1/inventory/management/variants/:variantId/allow-pre-order":     {"inventory:set_allow_pre_order"},
	"GET /api/v1/inventory/management/low-stock-variants":                        {"inventory:read"},
	"GET /api/v1/inventory/management/variants/:variantId/movements":             {"inventory:read"},
	"POST /api/v1/inventory/management/reserve":                                  {"inventory:reserve"},
	"POST /api/v1/inventory/management/release":                                  {"inventory:release"},
	"POST /api/v1/inventory/management/deduct":                                   {"inventory:deduct"},
	"POST /api/v1/inventory/management/return":                                   {"inventory:return"},

	"GET /api/v1/promotions":                               {"promotion:read"},
	"POST /api/v1/promotions":                              {"promotion:create"},
	"GET /api/v1/promotions/id/:promotionId":               {"promotion:read"},
	"PATCH /api/v1/promotions/id/:promotionId":             {"promotion:update"},
	"DELETE /api/v1/promotions/id/:promotionId":            {"promotion:delete"},
	"GET /api/v1/promotions/id/:promotionId/usage-stats":   {"promotion:read_usage_stats"},
	"GET /api/v1/flash-sales":                              {"flash_sale:read"},
	"POST /api/v1/flash-sales":                             {"flash_sale:create"},
	"GET /api/v1/flash-sales/id/:flashSaleId":              {"flash_sale:read"},
	"PATCH /api/v1/flash-sales/id/:flashSaleId":            {"flash_sale:update"},
	"DELETE /api/v1/flash-sales/id/:flashSaleId":           {"flash_sale:delete"},
	"GET /api/v1/bulk-discounts":                           {"bulk_discount:read"},
	"POST /api/v1/bulk-discounts":                          {"bulk_discount:create"},
	"GET /api/v1/bulk-discounts/id/:bulkDiscountTierId":    {"bulk_discount:read"},
	"PATCH /api/v1/bulk-discounts/id/:bulkDiscountTierId":  {"bulk_discount:update"},
	"DELETE /api/v1/bulk-discounts/id/:bulkDiscountTierId": {"bulk_discount:delete"},
	"POST /api/v1/loyalty/management/adjust":               {"loyalty:adjust"},
	"POST /api/v1/images":                                  {"image:upload"},
	"DELETE /api/v1/images":                                {"image:delete"},
	"POST /api/v1/reviews/images":                          {"review:upload_image"},

	"GET /api/v1/admin/returns":                                    {"return:list"},
	"POST /api/v1/admin/returns/:returnRequestId/approve":          {"return:approve"},
	"POST /api/v1/admin/returns/:returnRequestId/reject":           {"return:reject"},
	"POST /api/v1/admin/returns/:returnRequestId/confirm-received": {"return:confirm_received"},
	"POST /api/v1/admin/returns/:returnRequestId/refund":           {"return:refund"},

	"GET /api/v1/users":            {"user:list"},
	"POST /api/v1/users":           {"user:create"},
	"GET /api/v1/users/:userId":    {"user:read"},
	"PATCH /api/v1/users/:userId":  {"user:update"},
	"DELETE /api/v1/users/:userId": {"user:delete"},

	"GET /api/v1/management/roles":                                  {"role:read"},
	"POST /api/v1/management/roles":                                 {"role:create"},
	"GET /api/v1/management/roles/id/:roleId":                       {"role:read"},
	"PATCH /api/v1/management/roles/id/:roleId":                     {"role:update"},
	"DELETE /api/v1/management/roles/id/:roleId":                    {"role:delete"},
	"PATCH /api/v1/management/roles/id/:roleId/restore":             {"role:restore"},
	"PUT /api/v1/management/roles/id/:roleId/permissions":           {"role:replace_permissions"},
	"GET /api/v1/management/roles/id/:roleId/users":                 {"role:list_users"},
	"PATCH /api/v1/management/users/id/:userId/role":                {"user:assign_role"},
	"GET /api/v1/management/permissions":                            {"permission:read"},
	"POST /api/v1/management/permissions":                           {"permission:create"},
	"GET /api/v1/management/permissions/id/:permissionId":           {"permission:read"},
	"PATCH /api/v1/management/permissions/id/:permissionId":         {"permission:update"},
	"DELETE /api/v1/management/permissions/id/:permissionId":        {"permission:delete"},
	"PATCH /api/v1/management/permissions/id/:permissionId/restore": {"permission:restore"},
}
