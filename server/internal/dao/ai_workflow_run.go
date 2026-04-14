package dao

import "server/internal/dao/internal"

type aiWorkflowRunDao struct {
	*internal.AiWorkflowRunDao
}

var (
	AiWorkflowRun = aiWorkflowRunDao{internal.NewAiWorkflowRunDao()}
)