package dao

import "server/internal/dao/internal"

// aiWorkflowTaskDao is the data access object for the table ai_workflow_task.
type aiWorkflowTaskDao struct {
	*internal.AiWorkflowTaskDao
}

var (
	AiWorkflowTask = aiWorkflowTaskDao{internal.NewAiWorkflowTaskDao()}
)