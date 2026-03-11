package tryon

import (
	"encoding/json"
	"fmt"
	"strings"
)

const defaultAliyunQwenUserMessage = "阿里云百炼调用失败，请稍后重试。"

// Sources:
// 1. ali_error.md
// 2. https://bailian.console.aliyun.com/cn-beijing/?spm=5176.29619931.J_SEsSjsNv72yRuRFS2VknO.2.74cd10d7tR4oCb&tab=api#/api/?type=model&url=2712216
var aliyunQwenUserErrorMessagesByCode = map[string]string{
	"400-APIConnectionError":              "本地网络问题，通常是因为开启了代理。",
	"400-Arrearage":                       "API Key 所属的阿里云账号存在欠费，导致访问被拒绝。",
	"400-DataInspectionFailed":            "输入或者输出包含疑似敏感内容被绿网拦截。",
	"400-FlowNotPublished":                "流程未发布。",
	"400-InvalidFile.Format":              "文件格式不符合要求。",
	"400-InvalidImage.FileFormat":         "图片文件格式不支持。",
	"400-InvalidImageFormat":              "图片格式不符合要求。",
	"400-InvalidParameter.DataInspection": "下载图片或音频文件超时。",
	"400-InvalidURL":                      "输入的URL无效或缺失。",
	"400-InvalidURL.ConnectionRefused":    "下载被拒绝。",
	"400-InvalidURL.Timeout":              "下载超时。",
	"401-InvalidApiKey":                   "API Key 填写错误。",
	"401-NOT AUTHORIZED":                  "WorkspaceId值无效，或当前账号不是该业务空间的成员，或者请求的接入地址有误。",
	"403-AccessDenied":                    "接口调用权限或调用方式不符合要求。",
	"403-AccessDenied.Unpurchased":        "未开通阿里云百炼服务。",
	"403-AllocationQuota.FreeTierOnly":    "开启了免费额度用完即停，且免费额度已耗尽。",
	"403-App.AccessDenied":                "无权限访问应用或者模型。",
	"403-Model.AccessDenied":              "无权限调用对应的标准模型或自定义模型。",
	"403-Workspace.AccessDenied":          "无权限访问业务空间的应用或者模型。",
	"404-ModelNotFound":                   "当前访问的模型不存在，或您还未开通阿里云百炼服务。",
	"404-NotFound":                        "要查询或操作的资源不存在。",
	"404-WorkSpaceNotFound":               "工作空间不存在。",
	"404-model_not_supported":             "当前模型不支持以 OpenAI 兼容方式接入。",
	"429-CommodityNotPurchased":           "业务空间未订购。",
	"429-PostpaidBillOverdue":             "模型推理商品已失效。",
	"429-PrepaidBillOverdue":              "业务空间预付费账单到期。",
	"429-Throttling":                      "接口调用触发限流。",
	"429-Throttling.AllocationQuota":      "每秒钟或每分钟消耗Token数（TPS/TPM）触发限流。",
	"429-Throttling.BurstRate":            "调用频率骤增，触发系统稳定性保护机制。",
	"429-Throttling.RateQuota":            "调用频率（RPS/RPM）触发限流。",
	"500-InternalError":                   "内部错误。",
	"500-InternalError.Algo":              "服务异常。",
	"500-InternalError.FileUpload":        "文件上传失败。",
	"500-InternalError.Timeout":           "异步任务提交后，在3小时内未返回结果，导致超时。",
	"500-InternalError.Upload":            "生成结果上传失败。",
	"500-ModelServiceFailed":              "模型服务调用失败。",
	"500-RequestTimeOut":                  "请求超时。",
	"500-SystemError":                     "系统错误。",
	"503-ModelUnavailable":                "模型暂时无法提供服务。",
	"Arrearage":                           "API Key 所属的阿里云账号存在欠费，导致访问被拒绝。",
	"access_denied":                       "接口调用权限或调用方式不符合要求。",
	"data_inspection_failed":              "输入或者输出包含疑似敏感内容被绿网拦截。",
	"insufficient_quota":                  "每秒钟或每分钟消耗Token数（TPS/TPM）触发限流。",
	"internal_error":                      "内部错误。",
	"invalid_api_key":                     "API Key 填写错误。",
	"limit_burst_rate":                    "调用频率骤增，触发系统稳定性保护机制。",
	"limit_requests":                      "调用频率（RPS/RPM）触发限流。",
	"model_not_found":                     "当前访问的模型不存在，或您还未开通阿里云百炼服务。",
	"model_not_supported":                 "当前模型不支持以 OpenAI 兼容方式接入。",
}

var aliyunQwenUserErrorMessagesByCodeAndMessage = map[string]string{
	aliyunQwenErrorLookupKey("400-InvalidURL", "File size is larger than 15MB."):                                                                                                                                   "输入的音频文件超过最大限制15MB。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "File type is not supported. Allowed types are: .wav, .mp3."):                                                                                                       "输入的音频格式不合规。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "Invalid URL provided in your request."):                                                                                                                            "URL 无效。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "Required URL is missing or invalid, please check the request URL."):                                                                                                "输入的URL无效或缺失。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "The input audio is longer than xxs."):                                                                                                                              "输入的音频文件超过最大时长xx秒。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "The request URL is invalid, make sure the url is correct and is an image."):                                                                                        "输入的URL无效。",
	aliyunQwenErrorLookupKey("400-InvalidURL", "The request URL is invalid, please check the request URL is available and the request image format is one of the following types: JPEG, JPG, PNG, BMP, and WEBP."): "图片不可访问或下载的文件格式不支持。",
	aliyunQwenErrorLookupKey("403-AccessDenied", "Access denied."):                                                                                                                                                 "无权访问此模型。",
	aliyunQwenErrorLookupKey("403-AccessDenied", "Current user api does not support asynchronous calls."):                                                                                                          "接口不支持异步调用。",
	aliyunQwenErrorLookupKey("403-AccessDenied", "Invalid according to Policy: Policy expired."):                                                                                                                   "文件上传凭证已经过期。",
	aliyunQwenErrorLookupKey("403-AccessDenied", "current user api does not support synchronous calls."):                                                                                                           "接口不支持同步调用。",
	aliyunQwenErrorLookupKey("429-Throttling", "Too many requests in route. Please try again later."):                                                                                                              "请求过多触发限流。",
	aliyunQwenErrorLookupKey("429-Throttling.AllocationQuota", "Allocated quota exceeded, please increase your quota limit./ You exceeded your current quota, please check your plan and billing details."):        "每秒钟或每分钟消耗Token数（TPS/TPM）触发限流。",
	aliyunQwenErrorLookupKey("429-Throttling.AllocationQuota", "Free allocated quota exceeded."):                                                                                                                   "免费额度已到期或耗尽，且该模型暂不支持按量计费。",
	aliyunQwenErrorLookupKey("429-Throttling.AllocationQuota", "Too many requests. Batch requests are being throttled due to system capacity limits. Please try again later."):                                     "Batch请求过多触发限流。",
	aliyunQwenErrorLookupKey("500-InternalError", "An internal error has occured, please try again later or contact service support."):                                                                             "内部错误。",
	aliyunQwenErrorLookupKey("500-InternalError", "Internal server error!"):                                                                                                                                        "内部算法错误。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "An error occurred in model serving, error message is: [Request rejected by inference engine!]"):                                                            "模型服务底层服务器出现错误。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "An internal error has occured during algorithm execution."):                                                                                                "算法运行时发生错误。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "Embedding_pipeline_Error: xxx"):                                                                                                                            "图像或视频预处理出错。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "Inference error: Inference error."):                                                                                                                        "推理发生错误。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "Missing Content-Length of multimodal url."):                                                                                                                "URL请求的响应头信息缺失Content-Length字段。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "Receive batching backend response failed!"):                                                                                                                "服务内部错误。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "Role must be in [user, assistant]"):                                                                                                                        "messages数组中包含了非user角色的消息。",
	aliyunQwenErrorLookupKey("500-InternalError.Algo", "list index out of range"):                                                                                                                                  "messages 数组最后一位需为 User Message。",
	aliyunQwenErrorLookupKey("500-RequestTimeOut", "Request timed out, please try again later."):                                                                                                                   "请求超时。",
	aliyunQwenErrorLookupKey("500-RequestTimeOut", "Response timeout!"):                                                                                                                                            "请求超时。",
	aliyunQwenErrorLookupKey("503-ModelUnavailable", "Model is unavailable, please try again later."):                                                                                                              "模型暂时无法提供服务。",
}

var aliyunQwenUserErrorMessagesByMessage = map[string]string{
	"Access to model denied. Please make sure you are eligible for using the model.": "未开通阿里云百炼服务。",
	"Current user api does not support asynchronous calls.":                          "接口不支持异步调用。",
	"Invalid API-key provided.":                                                      "API Key 填写错误。",
	"Invalid image format or corrupted file":                                         "输入图片格式错误或文件损坏。",
	"No messages found in input":                                                     "请求参数中需要有messages字段。",
	"The free tier of the model has been exhausted. If you wish to continue access the model on a paid basis, please disable the \"use free tier only\" mode in the management console.": "开启了免费额度用完即停，且免费额度已耗尽。",
	"content length only support 2":                        "content数组长度仅支持为2。",
	"current user api does not support synchronous calls.": "接口不支持同步调用。",
	"download image failed":                                "图片不能下载。",
	"image format error":                                   "图片格式错误。",
	"lack of image or text":                                "请求参数缺少image或text字段。",
	"messages length only support 1":                       "messages数组长度仅支持1。",
	"num_images_per_prompt must be 1.":                     "请求参数不合法，参数n（生成图片数量）只能设置为1。",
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

func aliyunQwenErrorLookupKey(code string, message string) string {
	return strings.TrimSpace(code) + "\n" + strings.TrimSpace(message)
}

func resolveAliyunQwenUserMessage(info *aliyunQwenErrorInfo) string {
	if info == nil {
		return defaultAliyunQwenUserMessage
	}
	code := strings.TrimSpace(info.Code)
	rawMessage := strings.TrimSpace(info.Message)
	if message, ok := aliyunQwenUserErrorMessagesByCodeAndMessage[aliyunQwenErrorLookupKey(code, rawMessage)]; ok {
		return message
	}
	if message, ok := aliyunQwenUserErrorMessagesByMessage[rawMessage]; ok {
		return message
	}
	if message, ok := aliyunQwenUserErrorMessagesByCode[code]; ok {
		return message
	}
	return defaultAliyunQwenUserMessage
}
