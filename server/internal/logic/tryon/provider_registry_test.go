package tryon

import (
	"server/internal/consts"
	"server/internal/model/entity"
	"testing"
)

func TestResolveTryOnProviderAdapterKey(t *testing.T) {
	tests := []struct {
		name     string
		provider *entity.AiProvider
		want     string
	}{
		{name: "nil provider", provider: nil, want: ""},
		{name: "empty adapter key", provider: &entity.AiProvider{ProviderKey: consts.TryOnProviderKeyOpenAI}, want: ""},
		{name: "prefer adapter key", provider: &entity.AiProvider{ProviderKey: "aliyun-bailian", AdapterKey: consts.TryOnProviderKeyOpenAI}, want: consts.TryOnProviderKeyOpenAI},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveTryOnProviderAdapterKey(tt.provider); got != tt.want {
				t.Fatalf("resolveTryOnProviderAdapterKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolvedAdapterCanReuseOpenAIAdapter(t *testing.T) {
	provider := &entity.AiProvider{ProviderKey: "aliyun-bailian", AdapterKey: consts.TryOnProviderKeyOpenAI}
	adapter := getTryOnProviderAdapter(resolveTryOnProviderAdapterKey(provider))
	if adapter == nil {
		t.Fatal("expected openai-compatible provider to resolve openai adapter")
	}
}

func TestResolvedAdapterCanUseAliyunQwenAdapter(t *testing.T) {
	provider := &entity.AiProvider{ProviderKey: "aliyun-bailian", AdapterKey: consts.TryOnProviderKeyAliyunQwen}
	adapter := getTryOnProviderAdapter(resolveTryOnProviderAdapterKey(provider))
	if adapter == nil {
		t.Fatal("expected aliyun-bailian provider to resolve aliyun-qwen adapter")
	}
}
