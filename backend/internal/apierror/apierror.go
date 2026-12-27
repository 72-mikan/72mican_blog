// Package apierror は API のエラーレスポンス（設計/06 §1.2）。
// handler と middleware の両方から使う。
package apierror

import "github.com/gin-gonic/gin"

// エラーコード（設計/06 §1.2）。
const (
	CodeValidation         = "VALIDATION_ERROR"
	CodeInvalidSignature   = "INVALID_SIGNATURE"
	CodeUnauthenticated    = "UNAUTHENTICATED"
	CodeInvalidCredentials = "INVALID_CREDENTIALS" //nolint:gosec // エラーコードの名前で、秘密の値ではない
	CodeNotFound           = "NOT_FOUND"
	CodeConflict           = "CONFLICT"
	CodePayloadTooLarge    = "PAYLOAD_TOO_LARGE"
	CodeTooManyRequests    = "TOO_MANY_REQUESTS"
	CodeInternal           = "INTERNAL_ERROR"
)

// FieldError は入力値エラーの詳細。
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorBody はエラーレスポンスの中身。
type ErrorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

// ErrorResponse はエラーレスポンス（設計/06 §1.2）。
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// Abort はエラーレスポンスを返して処理を止める。
func Abort(c *gin.Context, status int, code, message string, details ...FieldError) {
	c.AbortWithStatusJSON(status, ErrorResponse{Error: ErrorBody{Code: code, Message: message, Details: details}})
}
