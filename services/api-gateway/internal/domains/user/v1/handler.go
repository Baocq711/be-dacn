package v1

import (
	"io"
	"net/http"

	httpErr "github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

const maxAvatarSize = 5 << 20 // 5MB

type Handler interface {
	GetMe(c *gin.Context)
	GetMyPermissions(c *gin.Context)
	UpdateMe(c *gin.Context)
	UploadAvatar(c *gin.Context)
	ListUsers(c *gin.Context)
	AdminGetUserById(c *gin.Context)
	AdminUpdateUserById(c *gin.Context)
	DeleteUserById(c *gin.Context)
	AdminCreateUser(c *gin.Context)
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
	return &handler{
		service:    deps.Service,
		mapper:     deps.Mapper,
		validation: deps.Validation,
	}
}

func (h *handler) GetMe(c *gin.Context) {
	res, err := h.service.GetMe(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToGetMeResponse(res))
}

func (h *handler) GetMyPermissions(c *gin.Context) {
	res, err := h.service.GetMyPermissions(c.Request.Context())
	if err != nil {
		c.Error(err)
		return
	}
	response.Ok(c, &GetMyPermissionsResponse{Permissions: res.Permissions})
}

func (h *handler) UpdateMe(c *gin.Context) {
	body, err := validate.JSON[UpdateMeBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &UpdateMeRequest{Body: *body}

	res, err := h.service.UpdateMe(c.Request.Context(), h.mapper.ToUpdateMeInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateMeResponse(res))
}

func (h *handler) UploadAvatar(c *gin.Context) {
	req, err := h.parseUploadAvatarRequest(c)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.UploadAvatar(c.Request.Context(), h.mapper.ToUploadAvatarInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUploadAvatarResponse(res))
}

func (h *handler) parseUploadAvatarRequest(c *gin.Context) (*UploadAvatarRequest, error) {
	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		return nil, httpErr.New().BadRequestError("File avatar không hợp lệ")
	}
	defer file.Close()

	if header.Size > maxAvatarSize {
		return nil, httpErr.New().
			WithStatusCode(http.StatusRequestEntityTooLarge).
			WithMessage("File avatar không được vượt quá 5MB")
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, httpErr.New().BadRequestError("Không thể đọc file avatar")
	}

	mimeType := http.DetectContentType(data)
	allowedMimeTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}
	if !allowedMimeTypes[mimeType] {
		return nil, httpErr.New().BadRequestError("Định dạng file không được hỗ trợ. Chỉ chấp nhận: JPEG, PNG, GIF, WebP")
	}

	return &UploadAvatarRequest{
		Form: UploadAvatarForm{
			Avatar:   data,
			FileName: header.Filename,
		},
	}, nil
}

func (h *handler) ListUsers(c *gin.Context) {
	query, err := validate.Query[ListUsersQuery](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &ListUsersRequest{Query: *query}

	res, err := h.service.ListUsers(c.Request.Context(), h.mapper.ToListUsersInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToListUsersResponse(res))
}

func (h *handler) AdminGetUserById(c *gin.Context) {
	uri, err := validate.URI[GetUserByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AdminGetUserByIdRequest{Uri: *uri}

	res, err := h.service.AdminGetUserById(c.Request.Context(), h.mapper.ToAdminGetUserByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToAdminGetUserByIdResponse(res))
}

func (h *handler) AdminUpdateUserById(c *gin.Context) {
	uri, err := validate.URI[GetUserByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	body, err := validate.JSON[AdminUpdateUserBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AdminUpdateUserByIdRequest{Uri: *uri, Body: *body}

	res, err := h.service.AdminUpdateUserById(c.Request.Context(), h.mapper.ToAdminUpdateUserByIdInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToAdminUpdateUserByIdResponse(res))
}

func (h *handler) AdminCreateUser(c *gin.Context) {
	body, err := validate.JSON[AdminCreateUserBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &AdminCreateUserRequest{Body: *body}

	res, err := h.service.AdminCreateUser(c.Request.Context(), h.mapper.ToAdminCreateUserInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToAdminCreateUserResponse(res))
}

func (h *handler) DeleteUserById(c *gin.Context) {
	uri, err := validate.URI[DeleteUserByIdUri](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &DeleteUserByIdRequest{Uri: *uri}

	if err := h.service.DeleteUserById(c.Request.Context(), h.mapper.ToDeleteUserByIdInput(req)); err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}
