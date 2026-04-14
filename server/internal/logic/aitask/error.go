package aitask

import (
	"errors"
	"fmt"
	"strings"
)

// TaskError wraps an error with the associated task number.
type TaskError struct {
	TaskNo string
	Cause  error
}

func (e *TaskError) Error() string {
	if e == nil || e.Cause == nil {
		return ""
	}
	return e.Cause.Error()
}

func (e *TaskError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// UserFacingError carries provider-specific error details and a user-friendly message.
type UserFacingError struct {
	ProviderKey string
	TaskNo      string
	Code        string
	RequestID   string
	RawMessage  string
	UserMessage string
	Cause       error
}

func (e *UserFacingError) Error() string {
	if e == nil {
		return ""
	}
	parts := make([]string, 0, 6)
	if e.ProviderKey != "" {
		parts = append(parts, fmt.Sprintf("provider=%s", e.ProviderKey))
	}
	if e.TaskNo != "" {
		parts = append(parts, fmt.Sprintf("taskNo=%s", e.TaskNo))
	}
	if e.Code != "" {
		parts = append(parts, fmt.Sprintf("code=%s", e.Code))
	}
	if e.RequestID != "" {
		parts = append(parts, fmt.Sprintf("request_id=%s", e.RequestID))
	}
	if e.RawMessage != "" {
		parts = append(parts, fmt.Sprintf("message=%s", e.RawMessage))
	}
	if e.Cause != nil {
		parts = append(parts, fmt.Sprintf("err=%v", e.Cause))
	}
	if len(parts) == 0 {
		return e.UserMessage
	}
	return fmt.Sprintf("generate failed (%s)", strings.Join(parts, ", "))
}

func (e *UserFacingError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// WrapTaskError wraps an error with the task number if not already wrapped.
func WrapTaskError(err error, taskNo string) error {
	taskNo = strings.TrimSpace(taskNo)
	if err == nil || taskNo == "" {
		return err
	}
	if GetTaskNo(err) != "" {
		return err
	}
	return &TaskError{TaskNo: taskNo, Cause: err}
}

// GetTaskNo extracts the task number from a wrapped error.
func GetTaskNo(err error) string {
	var userErr *UserFacingError
	if errors.As(err, &userErr) && strings.TrimSpace(userErr.TaskNo) != "" {
		return strings.TrimSpace(userErr.TaskNo)
	}
	var taskErr *TaskError
	if errors.As(err, &taskErr) {
		return strings.TrimSpace(taskErr.TaskNo)
	}
	return ""
}

// ResolveFailReason extracts a user-friendly failure reason from an error.
func ResolveFailReason(err error) string {
	var userErr *UserFacingError
	if errors.As(err, &userErr) && strings.TrimSpace(userErr.UserMessage) != "" {
		return strings.TrimSpace(userErr.UserMessage)
	}
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

// GetErrorProviderKey extracts the provider key from a UserFacingError.
func GetErrorProviderKey(err error) string {
	var userErr *UserFacingError
	if errors.As(err, &userErr) && userErr != nil {
		return strings.TrimSpace(userErr.ProviderKey)
	}
	return ""
}

// ErrorString safely converts an error to string.
func ErrorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
