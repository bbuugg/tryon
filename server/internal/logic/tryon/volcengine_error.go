package tryon

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	arkmodel "github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
)

const defaultVolcengineUserMessage = "生成失败，请稍后重试。"

type volcengineErrorMessageVariant struct {
	MessagePrefix string
	UserMessage   string
}

// https://www.volcengine.com/docs/82379/1299023?lang=zh
var volcengineUserErrorMessages = map[string]string{
	"MissingParameter":                                      "请求缺少必要参数，请查阅 API 文档。",
	"InvalidParameter":                                      "请求包含非法参数，请查阅 API 文档。",
	"InvalidEndpoint.ClosedEndpoint":                        "推理接入点处于已被关闭或暂时不可用，请稍后重试，或联系推理接入点管理员。",
	"SensitiveContentDetected":                              "输入文本可能包含敏感信息，请您使用其他 prompt。",
	"SensitiveContentDetected.SevereViolation":              "输入文本可能包含严重违规相关信息，请您使用其他 prompt。",
	"SensitiveContentDetected.Violence":                     "输入文本可能包含激进行为相关信息，请您使用其他 prompt。",
	"InputTextSensitiveContentDetected":                     "输入文本可能包含敏感信息，请您更换后重试。",
	"InputImageSensitiveContentDetected":                    "输入图像可能包含敏感信息，请您更换后重试。",
	"InputVideoSensitiveContentDetected":                    "输入视频可能包含敏感信息，请您更换后重试。",
	"InputAudioSensitiveContentDetected":                    "输入音频可能包含敏感信息，请您更换后重试。",
	"OutputTextSensitiveContentDetected":                    "生成的文字可能包含敏感信息，请您更换输入内容后重试。",
	"OutputImageSensitiveContentDetected":                   "生成的图像可能包含敏感信息，请您更换输入内容后重试。",
	"OutputVideoSensitiveContentDetected":                   "生成的视频可能包含敏感信息，请您更换输入内容后重试。",
	"OutputAudioSensitiveContentDetected":                   "生成的音频可能包含敏感信息，请您更换输入内容后重试。",
	"InputTextSensitiveContentDetected.PolicyViolation":     "输入文本可能违反平台规定，请您更换后重试。",
	"InputImageSensitiveContentDetected.PolicyViolation":    "输入图片可能违反平台规定，请您更换后重试。",
	"InputVideoSensitiveContentDetected.PolicyViolation":    "输入视频可能违反平台规定，请您更换后重试。",
	"InputAudioSensitiveContentDetected.PolicyViolation":    "输入音频可能违反平台规定，请您更换后重试。",
	"InputImageSensitiveContentDetected.PrivacyInformation": "输入图片可能包含真人，请您更换后重试。",
	"InputVideoSensitiveContentDetected.PrivacyInformation": "输入视频可能包含真人，请您更换后重试。",
	"InputTextRiskDetection":                                "火山引擎风险识别产品检测到输入文本可能包含敏感信息，请您更换后重试。",
	"InputImageRiskDetection":                               "火山引擎风险识别产品检测到输入图片可能包含敏感信息，请您更换后重试。",
	"OutputTextRiskDetection":                               "火山引擎风险识别产品检测到输出文本可能包含敏感信息，请您更换后重试。",
	"OutputImageRiskDetection":                              "火山引擎风险识别产品检测到输出图片可能包含敏感信息，请您更换后重试。",
	"ContentSecurityDetectionError":                         "火山引擎风险识别产品请求失败。",
	"InvalidParameter.{{Parameter}}":                        "请求参数值不合法。请检查参数值的正确性后重试。",
	"MissingParameter.{{Parameter}}":                        "缺少必要的请求参数。请确认请求参数后重试。",
	"Duplicate.Tags.Key":                                    "对象的标签存在重复 Key。",
	"InvalidArgumentError":                                  "请求中的 messages 列表里，有消息体缺少 role 字段。",
	"InvalidArgumentError.InvalidImageDetail":               "image_url 中的 detail 参数值无效，只接受 auto、high、low。",
	"InvalidArgumentError.InvalidPixelLimit":                "用户自定义的图片像素限制无效，请检查 min_pixels、max_pixels 后重试。",
	"InvalidImageURL.EmptyURL":                              "传入的图片 URL 为空。",
	"InvalidImageURL.InvalidFormat":                         "无法解析或处理图片，可能是 Base64 格式不正确、图片数据损坏或格式不支持。",
	"OutofContextError":                                     "当请求中包含图片时，文本和图片编码后的总 token 数超过了模型上下文长度限制。",
	"InvalidSubscription":                                   "Coding Plan 套餐未订阅或已过期。",
	"AuthenticationError":                                   "请求携带的 API Key 或 AK/SK 校验未通过，请您重新检查设置的鉴权凭证，或者查看 API 调用文档来排查问题。",
	"InvalidAccountStatus":                                  "当前使用的账号异常。",
	"OperationDenied.ConflictedValidationSet":               "无法同时上传验证集和设置训练集取样为验证集百分比，不支持该操作。",
	"OperationDenied.PermissionDenied":                      "您没有权限访问基础模型的配置，不支持该操作。",
	"OperationDenied.UnsupportedCustomizationType":          "模型不支持该训练方法，不支持该操作。",
	"OperationDenied.CustomizationNotSupported":             "基础模型的版本不支持该训练方法，不支持该操作。",
	"OperationDenied.ServiceNotOpen":                        "模型服务不可用，不支持该操作。请前往火山方舟控制台激活模型服务，或提交工单联系我们。",
	"OperationDenied.ServiceOverdue":                        "您的账单已逾期，不支持该操作。请前往火山费用中心充值。",
	"AccountOverdueError":                                   "当前账号欠费（余额<0），如需继续调用，请前往火山引擎费用中心进行充值，详细操作参见充值操作指引。",
	"AccessDenied":                                          "没有访问该资源的权限，请检查权限设置，或联系管理员添加白名单。",
	"OperationDenied.UnsupportedPhase":                      "操作失败，操作目标在特殊状态，请检查目标是否存在或者被锁定等特殊状态中。",
	"OperationDenied.FileQuotaExceeded":                     "当前账号已耗尽文件存储额度，如需继续使用，请删除历史文件。",
	"InvalidEndpointOrModel.NotFound":                       "模型或者推理接入点不存在或者您无权访问它。",
	"ModelNotOpen":                                          "当前账号暂未开通对应模型服务，请前往火山方舟控制台开通管理页开通对应模型服务。",
	"NotFound.{{Parameter}}":                                "指定资源找不到。请确认参数后重试。",
	"InvalidEndpointOrModel.ModelIDAccessDisabled":          "未能找到指定的模型 ID。你的账号不允许使用模型 ID 来调用模型，请确认账号权限或者使用有权限的推理接入点 ID 来调用模型服务。",
	"UnsupportedModel":                                      "当前模型不支持 Coding Plan。",
	"RateLimitExceeded.EndpointRPMExceeded":                 "请求所关联的推理接入点已超过 RPM（Requests Per Minute）限制，请稍后重试。",
	"RateLimitExceeded.EndpointTPMExceeded":                 "请求所关联的推理接入点已超过 TPM（Tokens Per Minute）限制，请稍后重试。",
	"ModelAccountRpmRateLimitExceeded":                      "请求已超过账户模型 RPM（Requests Per Minute）限制，请稍后重试，或者联系平台技术同学进行解决。",
	"ModelAccountTpmRateLimitExceeded":                      "请求已超过账户模型 TPM（Tokens Per Minute）限制，请稍后重试，或者联系平台技术同学进行解决。",
	"APIAccountRpmRateLimitExceeded":                        "当前账号该接口的 RPM（Requests Per Minute）限制已超出，请稍后重试。",
	"ModelAccountIpmRateLimitExceeded":                      "请求已超过账户模型 IPM（Images Per Minute）限制，请稍后重试，或者联系平台技术同学进行解决。",
	"ServerOverloaded":                                      "服务资源紧张，请您稍后重试。",
	"RequestBurstTooFast":                                   "请求量激增触发系统保护，请放缓流量提升速度，逐步增加请求量后再尝试。",
	"SetLimitExceeded":                                      "当前账号对对应模型已达到设置的推理限额值，如需继续调用，请前往火山方舟控制台开通管理页修改限额值或关闭安心体验模式。",
	"InflightBatchsizeExceeded":                             "您已经达到当前充值金额下的最大并发数限制，您可以充值解锁更大并发额度或降低并发数。",
	"AccountRateLimitExceeded":                              "请求超出 RPM / TPM 限制。",
	"InternalServiceError":                                  "内部系统异常，请您稍后重试。",
}

var volcengineUserErrorMessageVariants = map[string][]volcengineErrorMessageVariant{
	"InvalidParameter": {
		{
			MessagePrefix: "The parameter `instructions` specified in the request are not valid: caching is not supported for instructions.",
			UserMessage:   "Responses API 中，当配置过 instructions 字段信息，后续轮次无法配置 Caching 字段。",
		},
	},
	"InvalidArgumentError.UnknownRole": {
		{
			MessagePrefix: "Unknow the role of message:",
			UserMessage:   "消息体中的 role 值不被支持，如 user_。",
		},
		{
			MessagePrefix: "The Inference role not found:",
			UserMessage:   "指定的 inference_role 未在配置中定义。",
		},
	},
	"OperationDenied.InvalidState": {
		{
			MessagePrefix: "The specified context is in invalid state:",
			UserMessage:   "请求所关联的 Context ID 处于非空闲状态，不可调用。",
		},
		{
			MessagePrefix: "Operation is denied because the specified context is in invalid state:",
			UserMessage:   "请求的缓存信息状态是不可用状态。请查看缓存信息是否正在被更新中。",
		},
		{
			MessagePrefix: "The specified file is in invalid state:",
			UserMessage:   "请求所关联的 File ID 处于非可用状态，不可调用。",
		},
	},
	"QuotaExceeded": {
		{
			MessagePrefix: "Your account ",
			UserMessage:   "当前账号对对应模型的免费试用额度已消耗完毕，如需继续调用，请前往火山方舟控制台开通管理页开通对应模型服务。",
		},
		{
			MessagePrefix: "The request has exceeded the quota.",
			UserMessage:   "当前账号处于排队中状态的任务数已超过限制，请稍后重试。",
		},
		{
			MessagePrefix: "You have exceeded the 5-hour/weekly/monthly usage quota.",
			UserMessage:   "使用的额度超出 5 小时 / 周 / 月限额。",
		},
	},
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
	return fmt.Sprintf("generate failed (%s)", strings.Join(parts, ", "))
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
	rawMessage := strings.TrimSpace(info.Message)
	if variants, ok := volcengineUserErrorMessageVariants[code]; ok {
		for _, variant := range variants {
			if rawMessage == variant.MessagePrefix || strings.HasPrefix(rawMessage, variant.MessagePrefix) {
				return variant.UserMessage
			}
		}
	}
	if message, ok := volcengineUserErrorMessages[code]; ok {
		return message
	}
	return defaultVolcengineUserMessage
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
