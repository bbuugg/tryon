package dao

import "server/internal/dao/internal"

type aiWorkflowRunTaskDao struct {
	*internal.AiWorkflowRunTaskDao
}

var (
	AiWorkflowRunTask = aiWorkflowRunTaskDao{internal.NewAiWorkflowRunTaskDao()}
)