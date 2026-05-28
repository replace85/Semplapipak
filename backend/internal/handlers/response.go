package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	Code    string      `json:"code"`
	Details interface{} `json:"details,omitempty"`
}

type APIResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Error   *APIError   `json:"error"`
}

func Respond(c *gin.Context, status int, data interface{}, message string) {
	c.JSON(status, APIResponse{Data: data, Message: message, Error: nil})
}

func Fail(c *gin.Context, status int, code string, details interface{}) {
	c.JSON(status, APIResponse{
		Data:    nil,
		Message: "Request failed",
		Error:   &APIError{Code: code, Details: details},
	})
}

func NotFound(c *gin.Context) {
	Fail(c, http.StatusNotFound, "NOT_FOUND", nil)
}
