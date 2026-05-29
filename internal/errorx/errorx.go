package errorx

import (
	"context"
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
	Data       any    `json:"data,omitempty"`
	StatusCode int    `json:"-"`
}

func (e Error) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Detail)
	}
	return e.Message
}

func (e Error) WithDetail(format string, a ...any) Error {
	ee := e
	ee.Detail = fmt.Sprintf(format, a...)
	return ee
}

func (e Error) WithErr(err error) Error {
	ee := e
	ee.Detail = err.Error()
	return ee
}

func FromError(err error) Error {
	if err == nil {
		return Success
	}

	if errors.Is(err, context.Canceled) {
		return ErrContextCanceled
	}

	dme, ok := err.(Error)
	if !ok {
		dme = ErrUnknown
	}
	return dme
}

var (
	Success = Error{Code: "0", StatusCode: http.StatusOK, Message: "success"}

	ErrMissingToken = Error{Code: "100101004002", StatusCode: http.StatusUnauthorized, Message: "missing token"}
	ErrMissingUDID  = Error{Code: "100101004003", StatusCode: http.StatusBadRequest, Message: "missing udid"}
	ErrInvalidToken = Error{Code: "100101004004", StatusCode: http.StatusUnauthorized, Message: "invalid token"}

	ErrInvalidParameter       = Error{Code: "100200004001", StatusCode: http.StatusBadRequest, Message: "invalid parameter"}
	ErrRiskControl            = Error{Code: "100200004002", StatusCode: http.StatusForbidden, Message: "content is NSFW"}
	ErrContextCanceled        = Error{Code: "100200004003", StatusCode: http.StatusBadRequest, Message: "context canceled"}
	ErrInstructionUnsupported = Error{Code: "100200004004", StatusCode: http.StatusBadRequest, Message: "user instruction unsupported"}

	ErrRequestLLM = Error{Code: "100200005001", StatusCode: http.StatusInternalServerError, Message: "fail to call llm"}
	ErrUnknown    = Error{Code: "100200005999", StatusCode: http.StatusInternalServerError, Message: "Unknown internal server error"}
)
