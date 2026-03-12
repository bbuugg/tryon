package tryon

import (
	"server/internal/consts"
	"server/internal/logic/aitask"
	"server/internal/model/entity"
	"testing"
)

func TestHasConnectorOpenAI(t *testing.T) {
	// Adapter package init() registers all adapters.
	// This test verifies adapters are registered.
	if !aitask.HasConnector(consts.TryOnProviderKeyOpenAI) {
		t.Fatal("expected openai connector to be registered")
	}
}

func TestHasConnectorVolcengine(t *testing.T) {
	if !aitask.HasConnector(consts.TryOnProviderKeyVolcengine) {
		t.Fatal("expected volcengine connector to be registered")
	}
}

func TestHasConnectorGemini(t *testing.T) {
	if !aitask.HasConnector(consts.TryOnProviderKeyGemini) {
		t.Fatal("expected gemini connector to be registered")
	}
}

func TestHasConnectorAliyunQwen(t *testing.T) {
	if !aitask.HasConnector(consts.TryOnProviderKeyAliyunQwen) {
		t.Fatal("expected aliyun qwen connector to be registered")
	}
}

func TestResolvedAdapterCanReuseOpenAIAdapter(t *testing.T) {
	provider := &entity.AiProvider{ProviderKey: "aliyun-bailian", AdapterKey: consts.TryOnProviderKeyOpenAI}
	adapter := aitask.GetConnector(provider.AdapterKey)
	if adapter == nil {
		t.Fatal("expected openai-compatible provider to resolve openai adapter")
	}
}

func TestResolvedAdapterCanUseAliyunQwenAdapter(t *testing.T) {
	provider := &entity.AiProvider{ProviderKey: "aliyun-bailian", AdapterKey: consts.TryOnProviderKeyAliyunQwen}
	adapter := aitask.GetConnector(provider.AdapterKey)
	if adapter == nil {
		t.Fatal("expected aliyun-bailian provider to resolve aliyun-qwen adapter")
	}
}
