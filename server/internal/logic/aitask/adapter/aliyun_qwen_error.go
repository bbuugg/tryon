package adapter

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"server/internal/logic/aitask"
)

const defaultAliyunQwenUserMessage = "阿里云百炼调用失败，请稍后重试。"

type aliyunQwenErrorInfo struct {
	Code           string
	Message        string
	RequestID      string
	HTTPStatusCode int
}

type aliyunQwenErrorPayload struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

// NewAliyunQwenError creates a UserFacingError from aliyun qwen error data.
func NewAliyunQwenError(taskNo string, providerKey string, err error, info *aliyunQwenErrorInfo) *aitask.UserFacingError {
	if info == nil {
		info = &aliyunQwenErrorInfo{}
	}
	if err == nil {
		err = fmt.Errorf("阿里千问返回错误[%s]: %s", strings.TrimSpace(info.Code), strings.TrimSpace(info.Message))
	}
	return &aitask.UserFacingError{
		ProviderKey: strings.TrimSpace(providerKey),
		TaskNo:      strings.TrimSpace(taskNo),
		Code:        strings.TrimSpace(info.Code),
		RequestID:   strings.TrimSpace(info.RequestID),
		RawMessage:  strings.TrimSpace(info.Message),
		UserMessage: resolveAliyunQwenUserMessage(info),
		Cause:       err,
	}
}

// ExtractAliyunQwenErrorInfo extracts error info from various sources.
func ExtractAliyunQwenErrorInfo(statusCode int, response *aliyunQwenGenerationResponse, rawBody []byte, err error) *aliyunQwenErrorInfo {
	info := &aliyunQwenErrorInfo{HTTPStatusCode: statusCode}
	if response != nil {
		mergeAliyunQwenErrorInfo(info, &aliyunQwenErrorInfo{
			Code:      strings.TrimSpace(response.Code),
			Message:   strings.TrimSpace(response.Message),
			RequestID: strings.TrimSpace(response.RequestID),
		})
	}
	mergeAliyunQwenErrorInfo(info, parseAliyunQwenErrorText(string(rawBody)))
	mergeAliyunQwenErrorInfo(info, parseAliyunQwenErrorText(aitask.ErrorString(err)))
	if info.Code == "" && info.Message == "" && info.RequestID == "" && info.HTTPStatusCode == 0 {
		return nil
	}
	return info
}

func mergeAliyunQwenErrorInfo(dst *aliyunQwenErrorInfo, src *aliyunQwenErrorInfo) {
	if dst == nil || src == nil {
		return
	}
	if dst.Code == "" && src.Code != "" {
		dst.Code = src.Code
	}
	if dst.Message == "" && src.Message != "" {
		dst.Message = src.Message
	}
	if dst.RequestID == "" && src.RequestID != "" {
		dst.RequestID = src.RequestID
	}
	if dst.HTTPStatusCode == 0 && src.HTTPStatusCode != 0 {
		dst.HTTPStatusCode = src.HTTPStatusCode
	}
}

func parseAliyunQwenErrorText(text string) *aliyunQwenErrorInfo {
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
		if info := parseAliyunQwenErrorJSON(candidate); info != nil {
			return info
		}
	}
	return &aliyunQwenErrorInfo{Message: text}
}

func parseAliyunQwenErrorJSON(text string) *aliyunQwenErrorInfo {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var payload aliyunQwenErrorPayload
	if json.Unmarshal([]byte(text), &payload) == nil {
		if payload.Code != "" || payload.Message != "" || payload.RequestID != "" {
			return &aliyunQwenErrorInfo{
				Code:      strings.TrimSpace(payload.Code),
				Message:   strings.TrimSpace(payload.Message),
				RequestID: strings.TrimSpace(payload.RequestID),
			}
		}
	}
	var wrapped struct {
		Error *aliyunQwenErrorPayload `json:"error"`
	}
	if json.Unmarshal([]byte(text), &wrapped) == nil && wrapped.Error != nil {
		return &aliyunQwenErrorInfo{
			Code:      strings.TrimSpace(wrapped.Error.Code),
			Message:   strings.TrimSpace(wrapped.Error.Message),
			RequestID: strings.TrimSpace(wrapped.Error.RequestID),
		}
	}
	return nil
}

func resolveAliyunQwenUserMessage(info *aliyunQwenErrorInfo) string {
	log.Println("Resolving Aliyun Qwen user message with error info:", info)
	if info == nil {
		return defaultAliyunQwenUserMessage
	}
	return strings.TrimSpace(info.Message)
}
