package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

var ErrNotFound = errors.New("resource not found")

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e APIError) Error() string {
	return e.Code
}

func NewError(status int, code string, message string) APIError {
	return APIError{Status: status, Code: code, Message: message}
}

type Envelope struct {
	Data  any        `json:"data,omitempty"`
	Error *ErrorBody `json:"error,omitempty"`
}

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Envelope{Data: data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Envelope{Data: data})
}

func Fail(c *gin.Context, status int, code string, message string) {
	c.JSON(status, Envelope{Error: &ErrorBody{Code: code, Message: message}})
}

func FromError(c *gin.Context, err error) {
	if errors.Is(err, ErrNotFound) {
		Fail(c, http.StatusNotFound, "not_found", "Data tidak ditemukan.")
		return
	}
	var apiError APIError
	if errors.As(err, &apiError) {
		Fail(c, apiError.Status, apiError.Code, apiError.Message)
		return
	}

	Fail(c, http.StatusInternalServerError, "internal_error", "Terjadi kesalahan pada server.")
}
