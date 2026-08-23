package model

import (
	"errors"
	"fmt"
)

// 领域错误码，HTTP 层据此映射状态码（见 httpapi/respond.go）。
const (
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeInvalidInput       = "INVALID_INPUT"
	ErrCodeConflict           = "CONFLICT"
	ErrCodeInvalidState       = "INVALID_STATE"
	ErrCodeInferenceConflict  = "INFERENCE_CONFLICT"
	ErrCodeDuplicate          = "DUPLICATE"
	ErrCodeFrozenPublished    = "FROZEN_PUBLISHED"
	ErrCodeNotImplemented     = "NOT_IMPLEMENTED"
)

// DomainError 携带错误码与对用户可读的消息。
type DomainError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *DomainError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// 预置错误。
var (
	ErrNotFound          = &DomainError{Code: ErrCodeNotFound, Message: "资源不存在"}
	ErrNegativeThickness = &DomainError{Code: ErrCodeInvalidInput, Message: "切片厚度不能为负：顶深必须小于底深"}
	ErrDuplicateSlice    = &DomainError{Code: ErrCodeDuplicate, Message: "同一冰芯同一深度段禁止重复登记切片"}
	ErrReversedMarker    = &DomainError{Code: ErrCodeInvalidInput, Message: "年龄硬标记按深度顺序必须年龄单调不减"}
	ErrPublishedFrozen   = &DomainError{Code: ErrCodeFrozenPublished, Message: "已发布剖面冻结，禁止直接编辑"}
	ErrInvalidState      = &DomainError{Code: ErrCodeInvalidState, Message: "非法状态流转"}
	ErrBlockedInference  = &DomainError{Code: ErrCodeInferenceConflict, Message: "存在阻塞性约束冲突，无法推断"}
	ErrInferInProgress   = &DomainError{Code: ErrCodeConflict, Message: "同一剖面已有推断任务在运行"}
)

// NewNotFound 构造带资源的 404 错误。
func NewNotFound(resource, id string) *DomainError {
	return &DomainError{Code: ErrCodeNotFound, Message: fmt.Sprintf("%s %s 不存在", resource, id)}
}

// NewInvalidInput 构造带原因的 400 错误。
func NewInvalidInput(format string, args ...any) *DomainError {
	return &DomainError{Code: ErrCodeInvalidInput, Message: fmt.Sprintf(format, args...)}
}

// NewConflictError 构造 409 领域错误（与 Conflict 实体的构造器 NewConflict 区分）。
func NewConflictError(format string, args ...any) *DomainError {
	return &DomainError{Code: ErrCodeConflict, Message: fmt.Sprintf(format, args...)}
}

// NewInvalidStateMsg 构造非法状态流转错误。
func NewInvalidStateMsg(format string, args ...any) *DomainError {
	return &DomainError{Code: ErrCodeInvalidState, Message: fmt.Sprintf(format, args...)}
}

// IsDomainError 判断错误是否领域错误。
func IsDomainError(err error) bool {
	var de *DomainError
	return errors.As(err, &de)
}

// AsDomainError 将错误转为 *DomainError；非领域错误返回 nil。
func AsDomainError(err error) *DomainError {
	var de *DomainError
	if errors.As(err, &de) {
		return de
	}
	return nil
}
