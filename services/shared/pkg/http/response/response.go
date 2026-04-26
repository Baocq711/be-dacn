package response

import (
	"strings"

	"github.com/gin-gonic/gin"
)

type Meta struct {
	StatusCode int    `json:"statusCode,omitempty"`
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
}

func JSON(c *gin.Context, meta Meta) {
	if meta.Message == "" {
		meta.Message = "Success"
	}

	NormalizeNilSlices(meta.Data)
	c.JSON(meta.StatusCode, meta)
}

func Ok(c *gin.Context, data any, message ...string) {
	msg := ""
	if len(message) > 0 {
		msg = strings.Join(message, "; ")
	}
	JSON(c, Meta{
		StatusCode: 200,
		Message:    msg,
		Data:       data,
	})
}

func Created(c *gin.Context, data any, message ...string) {
	msg := ""
	if len(message) > 0 {
		msg = strings.Join(message, "; ")
	}
	JSON(c, Meta{
		StatusCode: 201,
		Message:    msg,
		Data:       data,
	})
}

func Accepted(c *gin.Context, data any, message ...string) {
	msg := ""
	if len(message) > 0 {
		msg = strings.Join(message, "; ")
	}
	JSON(c, Meta{
		StatusCode: 202,
		Message:    msg,
		Data:       data,
	})
}

func NoContent(c *gin.Context) {
	c.Status(204)
}
