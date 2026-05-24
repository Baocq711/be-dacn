package v1

import (
	"io"

	httpErr "github.com/Baocq711/be-dacn/shared/pkg/errors/http"
	"github.com/Baocq711/be-dacn/shared/pkg/http/response"
	"github.com/Baocq711/be-dacn/shared/pkg/http/validate"
	"github.com/Baocq711/be-dacn/shared/pkg/validation"
	"github.com/gin-gonic/gin"
)

type Handler interface {
	UploadImages(*gin.Context)
	UploadReviewImages(*gin.Context)
	DeleteImages(*gin.Context)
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

func (h *handler) UploadImages(c *gin.Context) {
	req, err := h.parseUploadImagesRequest(c)
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.UploadImages(c.Request.Context(), h.mapper.ToUploadImagesInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToUploadImagesResponse(res))
}

func (h *handler) UploadReviewImages(c *gin.Context) {
	req, err := h.parseUploadImagesRequestWithFolder(c, "reviews")
	if err != nil {
		c.Error(err)
		return
	}

	res, err := h.service.UploadImages(c.Request.Context(), h.mapper.ToUploadImagesInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.Created(c, h.mapper.ToUploadImagesResponse(res))
}

func (h *handler) DeleteImages(c *gin.Context) {
	body, err := validate.JSON[DeleteImagesBody](c, h.validation)
	if err != nil {
		c.Error(err)
		return
	}

	req := &DeleteImagesRequest{
		Body: *body,
	}

	err = h.service.DeleteImages(c.Request.Context(), h.mapper.ToDeleteImagesInput(req))
	if err != nil {
		c.Error(err)
		return
	}

	response.NoContent(c)
}

func (h *handler) parseUploadImagesRequest(c *gin.Context) (*UploadImagesRequest, error) {
	return h.parseUploadImagesRequestWithFolder(c, "")
}

func (h *handler) parseUploadImagesRequestWithFolder(c *gin.Context, fixedFolder string) (*UploadImagesRequest, error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, httpErr.New().BadRequestError("Lỗi định dạng multipart form")
	}

	folder := fixedFolder
	if folder == "" {
		folder = c.PostForm("folder")
	}

	files := form.File["files"]
	req := &UploadImagesRequest{
		Form: UploadImagesForm{
			Files:  make([]*ImageFile, 0, len(files)),
			Folder: folder,
		},
	}

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			return nil, httpErr.New().BadRequestError("Không thể đọc file upload")
		}

		data, readErr := io.ReadAll(file)
		closeErr := file.Close()

		if readErr != nil {
			return nil, httpErr.New().BadRequestError("Không thể đọc file upload")
		}

		if closeErr != nil {
			return nil, httpErr.New().BadRequestError("Không thể đóng file upload")
		}

		req.Form.Files = append(req.Form.Files, &ImageFile{
			Data:        data,
			FileName:    fileHeader.Filename,
			ContentType: fileHeader.Header.Get("Content-Type"),
		})
	}

	if h.validation != nil {
		if err := h.validation.Parse(c.Request.Context(), &req.Form); err != nil {
			return nil, httpErr.New().BadRequestError("Validation Error")
		}
	}

	return req, nil
}
