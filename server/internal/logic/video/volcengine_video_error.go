package video

import (
	"errors"
	"fmt"
	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"strings"
)

const defaultVolcengineVideoUserMessage = "视频生成失败，请稍后重试。"

type videoTaskUserFacingError struct {
	ProviderKey string
	TaskNo      string
	Code        string
	RequestID   string
	RawMessage  string
	UserMessage string
	Cause       error
}

func (e *videoTaskUserFacingError) Error() string {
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
	return fmt.Sprintf("video generate failed (%s)", strings.Join(parts, ", "))
}

func (e *videoTaskUserFacingError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

type volcengineVideoErrorInfo struct {
	Code           string
	Message        string
	RequestID      string
	HTTPStatusCode int
}

func newVolcengineVideoError(taskNo string, providerKey string, err error, responseErr *arkmodel.ContentGenerationError) *videoTaskUserFacingError {
	info := extractVolcengineVideoErrorInfo(err, responseErr)
	if info == nil {
		info = &volcengineVideoErrorInfo{}
	}
	if err == nil {
		err = fmt.Errorf("Volcengine 返回错误[%s]: %s", strings.TrimSpace(info.Code), strings.TrimSpace(info.Message))
	}
	
	return &videoTaskUserFacingError{
		ProviderKey: strings.TrimSpace(providerKey),
		TaskNo:      strings.TrimSpace(taskNo),
		Code:        strings.TrimSpace(info.Code),
		RequestID:   strings.TrimSpace(info.RequestID),
		RawMessage:  strings.TrimSpace(info.Message),
		UserMessage: strings.TrimSpace(info.Message), // For now, use raw message as user message if available
		Cause:       err,
	}
}

func extractVolcengineVideoErrorInfo(err error, responseErr *arkmodel.ContentGenerationError) *volcengineVideoErrorInfo {
	info := &volcengineVideoErrorInfo{}
	if responseErr != nil {
		info.Code = responseErr.Code
		info.Message = responseErr.Message
	}

	var apiErr *arkmodel.APIError
	if errors.As(err, &apiErr) {
		info.Code = apiErr.Code
		info.Message = apiErr.Message
		info.RequestID = apiErr.RequestId
		info.HTTPStatusCode = apiErr.HTTPStatusCode
	}

	return info
}
