package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
)

const maxBodyBytes = 1 << 20

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			tag := f.Tag.Get("json")
			if tag == "" {
				tag = f.Tag.Get("form")
			}
			name, _, _ := strings.Cut(tag, ",")
			return name
		})
	}
}

func BindJSON(c *gin.Context, dst any) error {
	return jsonError(decodeJSON(c, dst))
}

func BindOptionalJSON(c *gin.Context, dst any) error {
	err := decodeJSON(c, dst)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return jsonError(err)
}

func BindQuery(c *gin.Context, dst any) error {
	err := c.ShouldBindQuery(dst)
	if err == nil {
		return nil
	}
	if fields := invalidFields(err); fields != nil {
		return apperror.InvalidFields(fields)
	}
	return apperror.Invalid("query parameters have the wrong type", nil)
}

func ReadBody(c *gin.Context, limit int64) ([]byte, error) {
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, apperror.Invalid(fmt.Sprintf("file must be at most %d MB", limit>>20), nil)
	}
	if err != nil {
		return nil, apperror.Invalid("request body could not be read", nil)
	}
	return data, nil
}

func decodeJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	return c.ShouldBindJSON(dst)
}

func jsonError(err error) error {
	if err == nil {
		return nil
	}
	if fields := invalidFields(err); fields != nil {
		return apperror.InvalidFields(fields)
	}
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		return apperror.InvalidFields(map[string]string{wrongType.Field: "has the wrong type"})
	}
	var badTime *time.ParseError
	if errors.As(err, &badTime) {
		return apperror.Invalid("times must include a timezone, for example 2026-12-24T20:00:00+02:00", nil)
	}
	return apperror.Invalid("request body must be valid JSON", nil)
}

func invalidFields(err error) map[string]string {
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		return nil
	}
	fields := make(map[string]string, len(invalid))
	for _, fe := range invalid {
		fields[fe.Field()] = fieldMessage(fe)
	}
	return fields
}

func fieldMessage(fe validator.FieldError) string {
	unit := ""
	if fe.Kind() == reflect.String {
		unit = " characters"
	}
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return "must be at least " + fe.Param() + unit
	case "max":
		return "must be at most " + fe.Param() + unit
	case "oneof":
		return "must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "datetime":
		return "must be a date like " + fe.Param()
	default:
		return "is invalid"
	}
}
