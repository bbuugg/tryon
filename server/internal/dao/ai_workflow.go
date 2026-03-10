package dao

import "server/internal/dao/internal"

type aiWorkflowDao struct {
	*internal.AiWorkflowDao
}

var (
	AiWorkflow = aiWorkflowDao{internal.NewAiWorkflowDao()}
)