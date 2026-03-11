package tryon

import (
	"encoding/json"
	"fmt"
	"strings"
)

const defaultAliyunQwenUserMessage = "试衣生成失败，请稍后重试。若多次失败，可能是模型额度不足或图片格式不正确。"

// https://bailian.console.aliyun.com/cn-beijing/?spm=5176.29619931.J_SEsSjsNv72yRuRFS2VknO.2.74cd10d7tR4oCb&tab=api#/api/?type=model&url=2712216
var aliyunQwenUserErrorMessages = map[string]string{
	"400-Arrearage":                    "模型额度不足，请稍后重试或联系管理员充值额度。",
	"400-DataInspectionFailed":         "上传的图片未通过内容安全校验，请更换图片后重试。",
	"400-InvalidImageFormat":           "图片格式不正确，请上传 JPG、JPEG 或 PNG 格式的图片后重试。",
	"400-InvalidImage.FileFormat":      "图片格式不正确，请上传 JPG、JPEG 或 PNG 格式的图片后重试。",
	"400-InvalidFile.Format":           "图片格式不正确，请上传 JPG、JPEG 或 PNG 格式的图片后重试。",
	"400-InvalidURL":                   "图片地址无效，请重新上传图片后重试。",
	"400-InvalidURL.ConnectionRefused": "图片地址无法访问，请重新上传图片后重试。",
	"400-InvalidURL.Timeout":           "下载图片超时，请重新上传图片后重试。",
	"401-InvalidApiKey":                "试衣服务鉴权失败，请联系管理员检查阿里云百炼配置。",
	"403-AccessDenied":                 "试衣服务鉴权失败，请联系管理员检查阿里云百炼配置。",
	"403-AccessDenied.Unpurchased":     "试衣服务尚未开通，请联系管理员检查阿里云百炼配置。",
	"403-AllocationQuota.FreeTierOnly": "模型额度不足，请稍后重试或联系管理员充值额度。",
	"429-Throttling":                   "当前试衣请求较多，请稍后再试。",
	"429-Throttling.RateQuota":         "当前试衣请求较多，请稍后再试。",
	"429-Throttling.BurstRate":         "当前试衣请求较多，请稍后再试。",
	"429-Throttling.AllocationQuota":   "模型额度不足，请稍后重试或联系管理员充值额度。",
	"500-InternalError":                "阿里千问试衣服务暂时不可用，请稍后重试。",
	"500-RequestTimeOut":               "试衣生成超时，请稍后重试。",
	"503-ModelUnavailable":             "阿里千问当前模型暂时不可用，请稍后重试。",
}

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

func newAliyunQwenTryOnError(taskNo string, providerKey string, err error, info *aliyunQwenErrorInfo) *tryOnUserFacingError {
	if info == nil {
		info = &aliyunQwenErrorInfo{}
	}
	if err == nil {
		err = fmt.Errorf("阿里千问返回错误[%s]: %s", strings.TrimSpace(info.Code), strings.TrimSpace(info.Message))
	}
	return &tryOnUserFacingError{
		ProviderKey: strings.TrimSpace(providerKey),
		TaskNo:      strings.TrimSpace(taskNo),
		Code:        strings.TrimSpace(info.Code),
		RequestID:   strings.TrimSpace(info.RequestID),
		RawMessage:  strings.TrimSpace(info.Message),
		UserMessage: resolveAliyunQwenUserMessage(info),
		Cause:       err,
	}
}

func extractAliyunQwenErrorInfo(statusCode int, response *aliyunQwenGenerationResponse, rawBody []byte, err error) *aliyunQwenErrorInfo {
	info := &aliyunQwenErrorInfo{HTTPStatusCode: statusCode}
	if response != nil {
		mergeAliyunQwenErrorInfo(info, &aliyunQwenErrorInfo{
			Code:      strings.TrimSpace(response.Code),
			Message:   strings.TrimSpace(response.Message),
			RequestID: strings.TrimSpace(response.RequestID),
		})
	}
	mergeAliyunQwenErrorInfo(info, parseAliyunQwenErrorText(string(rawBody)))
	mergeAliyunQwenErrorInfo(info, parseAliyunQwenErrorText(errorString(err)))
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
	if info == nil {
		return defaultAliyunQwenUserMessage
	}
	code := strings.TrimSpace(info.Code)
	if message, ok := aliyunQwenUserErrorMessages[code]; ok {
		return message
	}
	codeLower := strings.ToLower(code)
	rawMessageLower := strings.ToLower(strings.TrimSpace(info.Message))

	switch {
	case strings.Contains(codeLower, "invalidimageformat") || strings.Contains(codeLower, "invalidimage.fileformat") || strings.Contains(codeLower, "invalidfile.format") || strings.Contains(rawMessageLower, "image format error") || strings.Contains(rawMessageLower, "invalid image format") || strings.Contains(rawMessageLower, "corrupted file"):
		return "图片格式不正确，请上传 JPG、JPEG 或 PNG 格式的图片后重试。"
	case strings.Contains(codeLower, "invalidurl") || strings.Contains(rawMessageLower, "download image failed") || strings.Contains(rawMessageLower, "connection refused"):
		return "图片地址无效或无法访问，请重新上传图片后重试。"
	case strings.Contains(codeLower, "datainspectionfailed") || strings.Contains(rawMessageLower, "data inspection") || strings.Contains(rawMessageLower, "security"):
		return "上传的图片未通过内容安全校验，请更换图片后重试。"
	case strings.Contains(rawMessageLower, "messages length only support 1") || strings.Contains(rawMessageLower, "content length only support 2") || strings.Contains(rawMessageLower, "lack of image or text") || strings.Contains(rawMessageLower, "num_images_per_prompt must be 1"):
		return "试衣请求参数不符合阿里千问要求，请联系管理员检查模型配置。"
	case strings.Contains(codeLower, "arrearage") || strings.Contains(codeLower, "allocationquota") || strings.Contains(codeLower, "freetieronly") || strings.Contains(rawMessageLower, "quota") || strings.Contains(rawMessageLower, "arrearage"):
		return "模型额度不足，请稍后重试或联系管理员充值额度。"
	case strings.Contains(codeLower, "invalidapikey") || strings.Contains(codeLower, "accessdenied") || strings.Contains(codeLower, "unpurchased") || info.HTTPStatusCode == 401 || info.HTTPStatusCode == 403:
		return "试衣服务鉴权失败，请联系管理员检查阿里云百炼配置。"
	case strings.Contains(codeLower, "throttling") || strings.Contains(codeLower, "ratequota") || strings.Contains(codeLower, "burstrate") || info.HTTPStatusCode == 429:
		return "当前试衣请求较多，请稍后再试。"
	case strings.Contains(codeLower, "timeout") || strings.Contains(rawMessageLower, "timeout"):
		return "试衣生成超时，请稍后重试。"
	case strings.Contains(codeLower, "modelunavailable") || strings.Contains(codeLower, "internalerror") || info.HTTPStatusCode >= 500:
		return "阿里千问试衣服务暂时不可用，请稍后重试。"
	default:
		return defaultAliyunQwenUserMessage
	}
}
