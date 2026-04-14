package dao

import "server/internal/dao/internal"

type aiWorkflowDefinitionTaskDao struct {
	*internal.AiWorkflowDefinitionTaskDao
}

var (
	AiWorkflowDefinitionTask = aiWorkflowDefinitionTaskDao{internal.NewAiWorkflowDefinitionTaskDao()}
)