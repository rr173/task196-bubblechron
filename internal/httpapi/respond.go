package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"task196-bubblechron/internal/model"
)

// errorBody 统一错误响应体。
type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// statusForCode 领域错误码 → HTTP 状态码。
func statusForCode(code string) int {
	switch code {
	case model.ErrCodeNotFound:
		return http.StatusNotFound
	case model.ErrCodeInvalidInput:
		return http.StatusBadRequest
	case model.ErrCodeConflict, model.ErrCodeDuplicate:
		return http.StatusConflict
	case model.ErrCodeInvalidState:
		return http.StatusConflict
	case model.ErrCodeInferenceConflict:
		return http.StatusUnprocessableEntity
	case model.ErrCodeFrozenPublished:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// writeJSON 写 JSON 响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("httpapi: 写响应失败: %v", err)
	}
}

// writeErr 把任意错误映射为统一错误响应。
func writeErr(w http.ResponseWriter, err error) {
	if de := model.AsDomainError(err); de != nil {
		writeJSON(w, statusForCode(de.Code), errorBodyFor(de))
		return
	}
	log.Printf("httpapi: 内部错误: %v", err)
	writeJSON(w, http.StatusInternalServerError, errorBodyFor(&model.DomainError{
		Code:    "INTERNAL",
		Message: "内部服务错误",
	}))
}

func errorBodyFor(de *model.DomainError) errorBody {
	var eb errorBody
	eb.Error.Code = de.Code
	eb.Error.Message = de.Message
	return eb
}

// decodeBody 解析 JSON 请求体到目标结构。
func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
