package httpx

import "github.com/gin-gonic/gin"

// Response is the standard API response envelope.
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// OK writes a success response with data.
func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Response{
		Code:    0,
		Message: "ok",
		Data:    data,
	})
}

// Error writes an error response with the given code and message.
func Error(c *gin.Context, code int, msg string) {
	c.JSON(200, Response{
		Code:    code,
		Message: msg,
	})
}

