package v1

import (
	"net/http"
	"strconv"

	"github.com/Baocq711/be-dacn/shared/pkg/grpc/metadata"
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Handler interface {
	ListMyNotifications(c *gin.Context)
	GetUnreadCount(c *gin.Context)
	MarkAsRead(c *gin.Context)
	MarkAllAsRead(c *gin.Context)
	ConnectWebsocket(c *gin.Context)
}

type HandlerDeps struct {
	Store  *Store
	Hub    *Hub
	Logger *logger.Logger
}

type handler struct {
	store    *Store
	hub      *Hub
	logger   *logger.Logger
	upgrader websocket.Upgrader
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{
		store:  deps.Store,
		hub:    deps.Hub,
		logger: deps.Logger,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func currentUserId(c *gin.Context) (string, bool) {
	md := metadata.GetRequestMetadataFromContext(c.Request.Context())
	if md.UserId == uuid.Nil {
		return "", false
	}
	return md.UserId.String(), true
}

func (h *handler) ListMyNotifications(c *gin.Context) {
	userId, ok := currentUserId(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Chưa đăng nhập"})
		return
	}
	page, _ := strconv.ParseInt(c.DefaultQuery("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.DefaultQuery("limit", "20"), 10, 64)
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	notifications, total, err := h.store.List(c.Request.Context(), userId, offset, limit)
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, gin.H{
		"notifications": notifications,
		"pagination": gin.H{
			"currentPage": page,
			"pageSize":    limit,
			"totalItems":  total,
			"totalPages":  (total + limit - 1) / limit,
		},
	})
}

func (h *handler) GetUnreadCount(c *gin.Context) {
	userId, ok := currentUserId(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Chưa đăng nhập"})
		return
	}
	count, err := h.store.UnreadCount(c.Request.Context(), userId)
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, gin.H{"unreadCount": count})
}

func (h *handler) MarkAsRead(c *gin.Context) {
	userId, ok := currentUserId(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Chưa đăng nhập"})
		return
	}
	notificationId := c.Param("notificationId")
	if _, err := uuid.Parse(notificationId); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "notificationId không hợp lệ"})
		return
	}
	if err := h.store.MarkAsRead(c.Request.Context(), userId, notificationId); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) MarkAllAsRead(c *gin.Context) {
	userId, ok := currentUserId(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Chưa đăng nhập"})
		return
	}
	if err := h.store.MarkAllAsRead(c.Request.Context(), userId); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) ConnectWebsocket(c *gin.Context) {
	userId, ok := currentUserId(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Chưa đăng nhập"})
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Warn("ws upgrade failed", logger.Attr("error", err))
		return
	}
	h.hub.Add(userId, conn)
	h.logger.Info("ws client connected", logger.Attr("userId", userId))

	defer func() {
		h.hub.Remove(userId, conn)
		_ = conn.Close()
		h.logger.Info("ws client disconnected", logger.Attr("userId", userId))
	}()

	for {
		if _, _, err := conn.NextReader(); err != nil {
			return
		}
	}
}
