package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ErrorResponse struct {
	Code           string `json:"code"`
	Reason         string `json:"reason"`
	Message        string `json:"message"`
	Status         string `json:"status"`
	ReferenceError string `json:"referenceError,omitempty"`
}

func writeTMFError(c *gin.Context, statusCode int, reason string, message string) {
	c.JSON(statusCode, ErrorResponse{
		Code:    strconv.Itoa(statusCode),
		Reason:  reason,
		Message: message,
		Status:  http.StatusText(statusCode),
	})
}
