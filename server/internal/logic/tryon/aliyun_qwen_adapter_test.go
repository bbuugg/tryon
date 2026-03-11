package tryon

import (
	"strings"
	"testing"
)

func TestBuildAliyunQwenGenerationEndpoint(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		want    string
	}{
		{name: "default base url", baseURL: "", want: "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"},
		{name: "api root", baseURL: "https://dashscope-intl.aliyuncs.com/api/v1", want: "https://dashscope-intl.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"},
		{name: "full endpoint", baseURL: "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation", want: "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"},
		{name: "domain only", baseURL: "https://dashscope.aliyuncs.com", want: "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := buildAliyunQwenGenerationEndpoint(tt.baseURL); got != tt.want {
				t.Fatalf("buildAliyunQwenGenerationEndpoint() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseAliyunQwenDataURL(t *testing.T) {
	format, payload, err := parseAliyunQwenDataURL("data:image/png;base64,Zm9v")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if format != "png" {
		t.Fatalf("expected png, got %s", format)
	}
	if payload != "Zm9v" {
		t.Fatalf("expected payload Zm9v, got %s", payload)
	}
}

func TestBuildAliyunQwenGenerationParametersRejectsInvalidN(t *testing.T) {
	_, err := buildAliyunQwenGenerationParameters(aliyunQwenModelConfig{N: 7})
	if err == nil {
		t.Fatal("expected error for unsupported aliyun qwen n")
	}
}

func TestValidateAliyunQwenEditModel(t *testing.T) {
	tests := []struct {
		name        string
		model       string
		wantErr     bool
		wantErrText string
	}{
		{name: "supports qwen image edit family", model: "qwen-image-edit-max"},
		{name: "supports qwen image 2 family", model: "qwen-image-2.0-pro"},
		{name: "rejects wan image to video family", model: "wan2.6-i2v-flash", wantErr: true, wantErrText: "万相图像/视频生成系列"},
		{name: "rejects qwen text to image family", model: "qwen-image-max", wantErr: true, wantErrText: "千问文生图模型"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAliyunQwenEditModel(tt.model)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("validateAliyunQwenEditModel(%q) expected error", tt.model)
				}
				if !strings.Contains(err.Error(), tt.wantErrText) {
					t.Fatalf("validateAliyunQwenEditModel(%q) error = %q, want contains %q", tt.model, err.Error(), tt.wantErrText)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateAliyunQwenEditModel(%q) unexpected error: %v", tt.model, err)
			}
		})
	}
}

func TestParseAliyunQwenErrorJSON(t *testing.T) {
	info := parseAliyunQwenErrorJSON(`{"code":"400-InvalidImageFormat","message":"image format error","request_id":"req-123"}`)
	if info == nil {
		t.Fatal("expected parsed aliyun qwen error info")
	}
	if info.Code != "400-InvalidImageFormat" || info.Message != "image format error" || info.RequestID != "req-123" {
		t.Fatalf("unexpected error info: %#v", info)
	}
}

func TestNewAliyunQwenTryOnError_InvalidImageFormat(t *testing.T) {
	err := newAliyunQwenTryOnError("task-001", "aliyun_qwen", nil, &aliyunQwenErrorInfo{
		Code:      "400-InvalidImageFormat",
		Message:   "image format error",
		RequestID: "req-123",
	})
	if err.UserMessage != "图片格式错误。" {
		t.Fatalf("unexpected user message: %q", err.UserMessage)
	}
	if resolveTryOnFailReason(err) != err.UserMessage {
		t.Fatalf("resolveTryOnFailReason() = %q, want %q", resolveTryOnFailReason(err), err.UserMessage)
	}
	if getTryOnTaskNo(err) != "task-001" {
		t.Fatalf("getTryOnTaskNo() = %q, want %q", getTryOnTaskNo(err), "task-001")
	}
}

func TestResolveAliyunQwenUserMessage_ByCodeAndMessage(t *testing.T) {
	got := resolveAliyunQwenUserMessage(&aliyunQwenErrorInfo{
		Code:    "429-Throttling.AllocationQuota",
		Message: "Free allocated quota exceeded.",
	})
	if got != "免费额度已到期或耗尽，且该模型暂不支持按量计费。" {
		t.Fatalf("resolveAliyunQwenUserMessage() = %q", got)
	}
}

func TestResolveAliyunQwenUserMessage_ByMessage(t *testing.T) {
	got := resolveAliyunQwenUserMessage(&aliyunQwenErrorInfo{Message: "download image failed"})
	if got != "图片不能下载。" {
		t.Fatalf("resolveAliyunQwenUserMessage() = %q", got)
	}
}

func TestResolveAliyunQwenUserMessage_ByCode(t *testing.T) {
	got := resolveAliyunQwenUserMessage(&aliyunQwenErrorInfo{Code: "500-SystemError"})
	if got != "系统错误。" {
		t.Fatalf("resolveAliyunQwenUserMessage() = %q", got)
	}
}

func TestResolveAliyunQwenUserMessage_Fallback(t *testing.T) {
	got := resolveAliyunQwenUserMessage(&aliyunQwenErrorInfo{Message: "download image failed: connection refused"})
	if got != defaultAliyunQwenUserMessage {
		t.Fatalf("resolveAliyunQwenUserMessage() = %q, want %q", got, defaultAliyunQwenUserMessage)
	}
}
