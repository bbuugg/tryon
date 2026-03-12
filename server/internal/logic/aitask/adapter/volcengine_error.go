package adapter

import (
	"encoding/json"
	"fmt"
	"strings"

	"server/internal/logic/aitask"

	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const defaultVolcengineUserMessage = "生成失败，请稍后重试。"

type volcengineErrorInfo struct {
	Code           string
	Message        string
	Param          string
	Type           string
	RequestID      string
	HTTPStatusCode int
}

type volcengineErrorPayload struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Param     string `json:"param"`
	Type      string `json:"type"`
	RequestID string `json:"request_id"`
}

// NewVolcengineError creates a UserFacingError from volcengine error data.
func NewVolcengineError(taskNo string, providerKey string, err error, responseErr *arkmodel.GenerateImagesError) *aitask.UserFacingError {
	info := extractVolcengineErrorInfo(err, responseErr)
	if info == nil {
		info = &volcengineErrorInfo{}
	}
	if err == nil {
		err = fmt.Errorf("Volcengine 返回错误[%s]: %s", strings.TrimSpace(info.Code), strings.TrimSpace(info.Message))
	}
	return &aitask.UserFacingError{
		ProviderKey: strings.TrimSpace(providerKey),
		TaskNo:      strings.TrimSpace(taskNo),
		Code:        strings.TrimSpace(info.Code),
		RequestID:   strings.TrimSpace(info.RequestID),
		RawMessage:  strings.TrimSpace(info.Message),
		UserMessage: resolveVolcengineUserMessage(info),
		Cause:       err,
	}
}

func extractVolcengineErrorInfo(err error, responseErr *arkmodel.GenerateImagesError) *volcengineErrorInfo {
	info := &volcengineErrorInfo{}
	if responseErr != nil {
		mergeVolcengineErrorInfo(info, &volcengineErrorInfo{
			Code:    strings.TrimSpace(responseErr.Code),
			Message: strings.TrimSpace(responseErr.Message),
		})
	}

	var apiErr *arkmodel.APIError
	if gerror.As(err, &apiErr) {
		mergeVolcengineErrorInfo(info, &volcengineErrorInfo{
			Code:           strings.TrimSpace(apiErr.Code),
			Message:        strings.TrimSpace(apiErr.Message),
			Type:           strings.TrimSpace(apiErr.Type),
			RequestID:      strings.TrimSpace(apiErr.RequestId),
			HTTPStatusCode: apiErr.HTTPStatusCode,
		})
		if apiErr.Param != nil {
			mergeVolcengineErrorInfo(info, &volcengineErrorInfo{Param: strings.TrimSpace(*apiErr.Param)})
		}
	}

	var requestErr *arkmodel.RequestError
	if gerror.As(err, &requestErr) {
		mergeVolcengineErrorInfo(info, &volcengineErrorInfo{
			RequestID:      strings.TrimSpace(requestErr.RequestId),
			HTTPStatusCode: requestErr.HTTPStatusCode,
		})
		mergeVolcengineErrorInfo(info, parseVolcengineErrorText(aitask.ErrorString(requestErr.Err)))
	}

	mergeVolcengineErrorInfo(info, parseVolcengineErrorText(aitask.ErrorString(err)))
	if info.Code == "" && info.Message == "" && info.RequestID == "" && info.HTTPStatusCode == 0 {
		return nil
	}
	return info
}

func mergeVolcengineErrorInfo(dst *volcengineErrorInfo, src *volcengineErrorInfo) {
	if dst == nil || src == nil {
		return
	}
	if dst.Code == "" && src.Code != "" {
		dst.Code = src.Code
	}
	if dst.Message == "" && src.Message != "" {
		dst.Message = src.Message
	}
	if dst.Param == "" && src.Param != "" {
		dst.Param = src.Param
	}
	if dst.Type == "" && src.Type != "" {
		dst.Type = src.Type
	}
	if dst.RequestID == "" && src.RequestID != "" {
		dst.RequestID = src.RequestID
	}
	if dst.HTTPStatusCode == 0 && src.HTTPStatusCode != 0 {
		dst.HTTPStatusCode = src.HTTPStatusCode
	}
}

func parseVolcengineErrorText(text string) *volcengineErrorInfo {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	candidates := []string{text}
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start >= 0 && end > start {
		candidates = append(candidates, text[start:end+1])
	}
	for _, candidate := range candidates {
		if info := parseVolcengineErrorJSON(candidate); info != nil {
			return info
		}
	}
	return nil
}

func parseVolcengineErrorJSON(text string) *volcengineErrorInfo {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var payload volcengineErrorPayload
	if json.Unmarshal([]byte(text), &payload) == nil {
		if payload.Code != "" || payload.Message != "" || payload.RequestID != "" {
			return &volcengineErrorInfo{
				Code:      strings.TrimSpace(payload.Code),
				Message:   strings.TrimSpace(payload.Message),
				Param:     strings.TrimSpace(payload.Param),
				Type:      strings.TrimSpace(payload.Type),
				RequestID: strings.TrimSpace(payload.RequestID),
			}
		}
	}
	var wrapped struct {
		Error *volcengineErrorPayload `json:"error"`
	}
	if json.Unmarshal([]byte(text), &wrapped) == nil && wrapped.Error != nil {
		return &volcengineErrorInfo{
			Code:      strings.TrimSpace(wrapped.Error.Code),
			Message:   strings.TrimSpace(wrapped.Error.Message),
			Param:     strings.TrimSpace(wrapped.Error.Param),
			Type:      strings.TrimSpace(wrapped.Error.Type),
			RequestID: strings.TrimSpace(wrapped.Error.RequestID),
		}
	}
	return nil
}

func resolveVolcengineUserMessage(info *volcengineErrorInfo) string {
	if info == nil {
		return defaultVolcengineUserMessage
	}
	return strings.TrimSpace(info.Message)
}
