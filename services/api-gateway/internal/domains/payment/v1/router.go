package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, mh ManagementHandler, ih InternalHandler, authMw gin.HandlerFunc, authorizationMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")
	{
		paymentsGroup := v1Group.Group("/payments")
		{
			paymentsGroup.GET("/vnpay/ipn", ih.VnpayIpn)
			paymentsGroup.GET("/vnpay/return", ih.VnpayReturn)
		}
		paymentsGroup.Use(authMw)
		{
			paymentsGroup.GET("/orders/:orderId", h.GetPaymentByOrderId)
			paymentsGroup.POST("/orders/:orderId/retry", h.RetryPayment)
			paymentsGroup.POST("/orders/:orderId/url", h.CreatePaymentUrl)

			managementGroup := paymentsGroup.Group("/management")
			managementGroup.Use(authorizationMw)
			{
				managementGroup.GET("", mh.ListPayments)
				managementGroup.GET("/id/:paymentId", mh.GetPayment)
				managementGroup.GET("/orders/:orderId", mh.GetPaymentByOrderId)
				managementGroup.PATCH("/orders/:orderId/method", mh.UpdatePaymentMethod)
				managementGroup.PATCH("/id/:paymentId/status", mh.UpdatePaymentStatus)
				managementGroup.POST("/orders/:orderId/retry", mh.RetryPayment)
				managementGroup.DELETE("/id/:paymentId", mh.SoftDeletePayment)
				managementGroup.PATCH("/id/:paymentId/restore", mh.RestorePayment)
				managementGroup.POST("/orders/:orderId/refund", mh.RefundPayment)
			}
		}
	}
}
