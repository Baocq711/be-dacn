package v1

import (
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	ListRoles(*gin.Context)
	CreateRole(*gin.Context)
	GetRoleById(*gin.Context)
	UpdateRole(*gin.Context)
	SoftDeleteRole(*gin.Context)
	RestoreRole(*gin.Context)
	ReplaceRolePermissions(*gin.Context)
	ListUsersByRole(*gin.Context)
	AssignUserRole(*gin.Context)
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

func (h *handler) ListRoles(c *gin.Context) {
	query, err := validate.Query[ListRolesQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListRolesRequest{Query: *query}
	res, err := h.service.ListRoles(c.Request.Context(), h.mapper.ToListRolesInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListRolesResponse(res))
}

func (h *handler) CreateRole(c *gin.Context) {
	body, err := validate.JSON[CreateRoleBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &CreateRoleRequest{Body: *body}
	res, err := h.service.CreateRole(c.Request.Context(), h.mapper.ToCreateRoleInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Created(c, h.mapper.ToCreateRoleResponse(res))
}

func (h *handler) GetRoleById(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[GetRoleByIdQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &GetRoleByIdRequest{Uri: *uri, Query: *query}
	res, err := h.service.GetRoleById(c.Request.Context(), h.mapper.ToGetRoleByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToGetRoleByIdResponse(res))
}

func (h *handler) UpdateRole(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[UpdateRoleBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &UpdateRoleRequest{Uri: *uri, Body: *body}
	res, err := h.service.UpdateRole(c.Request.Context(), h.mapper.ToUpdateRoleInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToUpdateRoleResponse(res))
}

func (h *handler) SoftDeleteRole(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &SoftDeleteRoleRequest{Uri: *uri}
	if err := h.service.SoftDeleteRole(c.Request.Context(), h.mapper.ToSoftDeleteRoleInput(req)); err != nil {
		c.Error(err)
		return
	}
	response.NoContent(c)
}

func (h *handler) RestoreRole(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &RestoreRoleRequest{Uri: *uri}
	res, err := h.service.RestoreRole(c.Request.Context(), h.mapper.ToRestoreRoleInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToRestoreRoleResponse(res))
}

func (h *handler) ReplaceRolePermissions(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[ReplaceRolePermissionsBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ReplaceRolePermissionsRequest{Uri: *uri, Body: *body}
	res, err := h.service.ReplaceRolePermissions(c.Request.Context(), h.mapper.ToReplaceRolePermissionsInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToReplaceRolePermissionsResponse(res))
}

func (h *handler) ListUsersByRole(c *gin.Context) {
	uri, err := validate.URI[RoleIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	query, err := validate.Query[ListUsersByRoleQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &ListUsersByRoleRequest{Uri: *uri, Query: *query}
	res, err := h.service.ListUsersByRole(c.Request.Context(), h.mapper.ToListUsersByRoleInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToListUsersByRoleResponse(res))
}

func (h *handler) AssignUserRole(c *gin.Context) {
	uri, err := validate.URI[AssignUserRoleUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	body, err := validate.JSON[AssignUserRoleBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}
	req := &AssignUserRoleRequest{Uri: *uri, Body: *body}
	res, err := h.service.AssignUserRole(c.Request.Context(), h.mapper.ToAssignUserRoleInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, h.mapper.ToAssignUserRoleResponse(res))
}
