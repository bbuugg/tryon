package tryon

import "testing"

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
