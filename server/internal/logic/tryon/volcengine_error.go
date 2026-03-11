package tryon

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

const defaultVolcengineUserMessage = "试衣生成失败，请稍后重试。若多次失败，可能是模型额度不足或图片格式不正确。"

// https://www.volcengine.com/docs/82379/1299023?lang=zh
var volcengineUserErrorMessages = map[string]string{
	"InvalidParameter.UnsupportedImageFormat": "图片格式不支持，请上传 JPG、JPEG 或 PNG 格式的图片后重试。",
	"InvalidParameter.InvalidImageUrl":        "图片地址无效，请重新上传图片后重试。",
	"InvalidParameter.InvalidImage":           "图片内容无效，请确认图片未损坏且格式正确后重试。",
	"InvalidParameter.InvalidImageSize":       "图片尺寸不符合要求，请上传清晰的人像图和服饰图后重试。",
	"InvalidParameter.ImageTooLarge":          "图片过大，请压缩后重试。",
	"InvalidParameter.ImageTooSmall":          "图片过小，请上传更清晰的图片后重试。",
	"Unauthorized":                            "试衣服务鉴权失败，请联系管理员检查火山引擎配置。",
	"AuthenticationError":                     "试衣服务鉴权失败，请联系管理员检查火山引擎配置。",
	"InvalidAuthentication":                   "试衣服务鉴权失败，请联系管理员检查火山引擎配置。",
	"QuotaExceeded":                           "模型额度不足，请稍后重试或联系管理员充值额度。",
	"InsufficientBalance":                     "模型额度不足，请稍后重试或联系管理员充值额度。",
	"AccountBalanceInsufficient":              "模型额度不足，请稍后重试或联系管理员充值额度。",
	"TooManyRequests":                         "当前试衣请求较多，请稍后再试。",
	"RateLimitExceeded":                       "当前试衣请求较多，请稍后再试。",
	"RequestTimeout":                          "试衣生成超时，请稍后重试。",
}

type tryOnTaskError struct {
	TaskNo string
	Cause  error
}

func (e *tryOnTaskError) Error() string {
	if e == nil || e.Cause == nil {
		return ""
	}
	return e.Cause.Error()
}

func (e *tryOnTaskError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

type tryOnUserFacingError struct {
	ProviderKey string
	TaskNo      string
	Code        string
	RequestID   string
	RawMessage  string
	UserMessage string
	Cause       error
}

func (e *tryOnUserFacingError) Error() string {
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
	return fmt.Sprintf("try-on failed (%s)", strings.Join(parts, ", "))
}

func (e *tryOnUserFacingError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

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

func wrapTryOnTaskError(err error, taskNo string) error {
	taskNo = strings.TrimSpace(taskNo)
	if err == nil || taskNo == "" {
		return err
	}
	if getTryOnTaskNo(err) != "" {
		return err
	}
	return &tryOnTaskError{TaskNo: taskNo, Cause: err}
}

func getTryOnTaskNo(err error) string {
	var userErr *tryOnUserFacingError
	if errors.As(err, &userErr) && strings.TrimSpace(userErr.TaskNo) != "" {
		return strings.TrimSpace(userErr.TaskNo)
	}
	var taskErr *tryOnTaskError
	if errors.As(err, &taskErr) {
		return strings.TrimSpace(taskErr.TaskNo)
	}
	return ""
}

func resolveTryOnFailReason(err error) string {
	var userErr *tryOnUserFacingError
	if errors.As(err, &userErr) && strings.TrimSpace(userErr.UserMessage) != "" {
		return strings.TrimSpace(userErr.UserMessage)
	}
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

func newVolcengineTryOnError(taskNo string, providerKey string, err error, responseErr *arkmodel.GenerateImagesError) *tryOnUserFacingError {
	info := extractVolcengineErrorInfo(err, responseErr)
	if info == nil {
		info = &volcengineErrorInfo{}
	}
	if err == nil {
		err = fmt.Errorf("Volcengine 返回错误[%s]: %s", strings.TrimSpace(info.Code), strings.TrimSpace(info.Message))
	}
	return &tryOnUserFacingError{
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
	if errors.As(err, &apiErr) {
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
	if errors.As(err, &requestErr) {
		mergeVolcengineErrorInfo(info, &volcengineErrorInfo{
			RequestID:      strings.TrimSpace(requestErr.RequestId),
			HTTPStatusCode: requestErr.HTTPStatusCode,
		})
		mergeVolcengineErrorInfo(info, parseVolcengineErrorText(errorString(requestErr.Err)))
	}

	mergeVolcengineErrorInfo(info, parseVolcengineErrorText(errorString(err)))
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
	code := strings.TrimSpace(info.Code)
	if message, ok := volcengineUserErrorMessages[code]; ok {
		return message
	}
	codeLower := strings.ToLower(code)
	rawMessageLower := strings.ToLower(strings.TrimSpace(info.Message))
	paramLower := strings.ToLower(strings.TrimSpace(info.Param))

	switch {
	case strings.Contains(codeLower, "unsupportedimageformat"):
		return "图片格式不支持，请上传 JPG、JPEG 或 PNG 格式的图片后重试。"
	case strings.Contains(codeLower, "image") && (strings.Contains(codeLower, "invalid") || strings.Contains(rawMessageLower, "invalid base64 image") || strings.Contains(rawMessageLower, "image_url") || strings.Contains(paramLower, "image")):
		return "图片内容或地址无效，请重新上传清晰的 JPG、JPEG 或 PNG 图片后重试。"
	case strings.Contains(codeLower, "quota") || strings.Contains(codeLower, "balance") || strings.Contains(codeLower, "insufficient") || strings.Contains(rawMessageLower, "quota") || strings.Contains(rawMessageLower, "balance"):
		return "模型额度不足，请稍后重试或联系管理员充值额度。"
	case strings.Contains(codeLower, "unauthorized") || strings.Contains(codeLower, "authentication") || strings.Contains(codeLower, "auth") || strings.Contains(codeLower, "api_key") || info.HTTPStatusCode == 401 || info.HTTPStatusCode == 403:
		return "试衣服务鉴权失败，请联系管理员检查火山引擎配置。"
	case strings.Contains(codeLower, "rate") || strings.Contains(codeLower, "throttle") || strings.Contains(codeLower, "too_many") || strings.Contains(codeLower, "toomanyrequests") || info.HTTPStatusCode == 429:
		return "当前试衣请求较多，请稍后再试。"
	case strings.Contains(codeLower, "timeout") || strings.Contains(rawMessageLower, "timeout"):
		return "试衣生成超时，请稍后重试。"
	default:
		return defaultVolcengineUserMessage
	}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
