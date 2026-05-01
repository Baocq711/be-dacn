package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListPermissions(*gin.Context)
	CreatePermission(*gin.Context)
	GetPermissionById(*gin.Context)
	UpdatePermission(*gin.Context)
	SoftDeletePermission(*gin.Context)
	RestorePermission(*gin.Context)
}

type handler struct {
	service    Service
	mapper     HandlerMapper
	validation *validation.Validation
}

type HandlerDeps struct {
	Service    Service
	Mapper     HandlerMapper
	Validation *validation.Validation
}

func NewHandler(deps HandlerDeps) Handler {
	return &handler{service: deps.Service, mapper: deps.Mapper, validation: deps.Validation}
}

func (h *handler) ListPermissions(c *gin.Context) {
	query, err := validate.Query[ListPermissionsQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListPermissionsRequest{Query: *query}
	res, err := h.service.ListPermissions(c.Request.Context(), h.mapper.ToListPermissionsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListPermissionsResponse(res))
}

func (h *handler) CreatePermission(c *gin.Context) {
	body, err := validate.JSON[CreatePermissionBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreatePermissionRequest{Body: *body}
	res, err := h.service.CreatePermission(c.Request.Context(), h.mapper.ToCreatePermissionInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreatePermissionResponse(res))
}

func (h *handler) GetPermissionById(c *gin.Context) {
	uri, err := validate.URI[PermissionIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetPermissionByIdRequest{Uri: *uri}
	res, err := h.service.GetPermissionById(c.Request.Context(), h.mapper.ToGetPermissionByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetPermissionByIdResponse(res))
}

func (h *handler) UpdatePermission(c *gin.Context) {
	uri, err := validate.URI[PermissionIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdatePermissionBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdatePermissionRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdatePermission(c.Request.Context(), h.mapper.ToUpdatePermissionInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdatePermissionResponse(res))
}

func (h *handler) SoftDeletePermission(c *gin.Context) {
	uri, err := validate.URI[PermissionIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &SoftDeletePermissionRequest{Uri: *uri}
	if err := h.service.SoftDeletePermission(c.Request.Context(), h.mapper.ToSoftDeletePermissionInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) RestorePermission(c *gin.Context) {
	uri, err := validate.URI[PermissionIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RestorePermissionRequest{Uri: *uri}
	res, err := h.service.RestorePermission(c.Request.Context(), h.mapper.ToRestorePermissionInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRestorePermissionResponse(res))
}
