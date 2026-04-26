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

type Handler interface {
	GetMe(c *gin.Context)
	UpdateMe(c *gin.Context)
	UploadAvatar(c *gin.Context)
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

func (h *handler) UpdateMe(c *gin.Context) {
	req, err := validate.JSON[UpdateMeRequest](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.UpdateMe(c.Request.Context(), h.mapper.ToUpdateMe(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUpdateMeResponse(res))
}

const maxAvatarSize = 5 << 20 // 5MB

func (h *handler) UploadAvatar(c *gin.Context) {
	file, header, err := c.Request.FormFile("avatar")
	if err != nil {
		c.Error(httpErr.New().BadRequestError("File avatar không hợp lệ"))
		return
	}
	defer file.Close()

	if header.Size > maxAvatarSize {
		c.Error(httpErr.New().WithStatusCode(http.StatusRequestEntityTooLarge).WithMessage("File avatar không được vượt quá 5MB"))
		return
	}

	data, err := io.ReadAll(file)
	if err != nil {
		c.Error(httpErr.New().BadRequestError("Không thể đọc file avatar"))
		return
	}

	mimeType := http.DetectContentType(data)
	allowedMimeTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}
	if !allowedMimeTypes[mimeType] {
		c.Error(httpErr.New().BadRequestError("Định dạng file không được hỗ trợ. Chỉ chấp nhận: JPEG, PNG, GIF, WebP"))
		return
	}

	uploadAvatarInput := UploadAvatarInput{
		Avatar:   data,
		FileName: header.Filename,
	}
	res, err := h.service.UploadAvatar(c.Request.Context(), &uploadAvatarInput)
	if err != nil {
		c.Error(err)
		return
	}

	response.Ok(c, h.mapper.ToUploadAvatarResponse(res))
}
