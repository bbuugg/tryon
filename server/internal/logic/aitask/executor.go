package aitask

import (
	"context"
	"fmt"
	"server/internal/model/entity"
)

func Execute(ctx context.Context, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error) {
	connector := GetConnector(provider.AdapterKey)
	if connector == nil {
		// Fallback or error
		return nil, fmt.Errorf("未找到对应服务商的连接器: %s", provider.AdapterKey)
	}
	return connector.Generate(ctx, req, provider, modelItem)
}

func FetchStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*TaskResult, error) {
	connector := GetConnector(provider.AdapterKey)
	if connector == nil {
		return nil, fmt.Errorf("未找到对应服务商的连接器: %s", provider.AdapterKey)
	}
	return connector.GetStatus(ctx, taskID, provider)
}
