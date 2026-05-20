package v1

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, h Handler, authMw gin.HandlerFunc) {
	v1Group := rg.Group("/v1")

	notif := v1Group.Group("/notifications", authMw)
	{
		notif.GET("", h.ListMyNotifications)
		notif.GET("/unread-count", h.GetUnreadCount)
		notif.POST("/:notificationId/mark-as-read", h.MarkAsRead)
		notif.POST("/mark-all-as-read", h.MarkAllAsRead)
		notif.GET("/ws", h.ConnectWebsocket)
	}
}
