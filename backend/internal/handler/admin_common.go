package handler

import (
	"errors"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"github.com/72-mikan/72mican_blog/backend/internal/apierror"
	"github.com/72-mikan/72mican_blog/backend/internal/service"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// pathID はパスの :id を返す。UUID の形式でなければ 404 を返して false。
func pathID(c *gin.Context) (string, bool) {
	id := c.Param("id")
	if !uuidPattern.MatchString(id) {
		notFound(c)
		return "", false
	}
	return id, true
}

func badRequest(c *gin.Context, details ...apierror.FieldError) {
	apierror.Abort(c, http.StatusBadRequest, apierror.CodeValidation, "入力内容に誤りがあります", details...)
}

// writeServiceError は service のエラーを HTTP の応答にする。
func writeServiceError(c *gin.Context, err error) {
	var inv *service.InvalidInputError
	switch {
	case errors.As(err, &inv):
		details := make([]apierror.FieldError, 0, len(inv.Fields))
		for _, f := range inv.Fields {
			details = append(details, apierror.FieldError{Field: f.Field, Message: f.Message})
		}
		badRequest(c, details...)
	case errors.Is(err, service.ErrNotFound):
		notFound(c)
	case errors.Is(err, service.ErrConflict):
		apierror.Abort(c, http.StatusConflict, apierror.CodeConflict, "すでに使われています",
			apierror.FieldError{Field: "slug", Message: "すでに使われています"})
	case errors.Is(err, service.ErrStale):
		apierror.Abort(c, http.StatusConflict, apierror.CodeConflict, "ほかの画面で更新されています。最新の内容を読み込んでからやり直してください")
	case errors.Is(err, service.ErrBadMove):
		badRequest(c, apierror.FieldError{Field: "status", Message: "このステータスには変更できません"})
	default:
		internalError(c, err)
	}
}

func noStore(c *gin.Context) { c.Header("Cache-Control", "no-store") }
