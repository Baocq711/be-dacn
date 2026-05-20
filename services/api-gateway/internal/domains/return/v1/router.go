package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	user := v1Group.Group("/returns", authMw)
	{
		user.POST("", h.CreateReturnRequest)
		user.GET("", h.ListMyReturnRequests)
		user.GET("/:returnRequestId", h.GetReturnRequestById)
		user.POST("/:returnRequestId/cancel", h.CancelReturnRequest)
	}

	admin := v1Group.Group("/admin/returns", authMw, authorizationMw)
	{
		admin.GET("", mh.ListReturnRequestsForAdmin)
		admin.POST("/:returnRequestId/approve", mh.ApproveReturnRequest)
		admin.POST("/:returnRequestId/reject", mh.RejectReturnRequest)
		admin.POST("/:returnRequestId/confirm-received", mh.ConfirmReturnReceived)
		admin.POST("/:returnRequestId/refund", mh.ProcessRefund)
	}
}
