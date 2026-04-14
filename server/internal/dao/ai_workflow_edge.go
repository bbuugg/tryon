package dao

import "server/internal/dao/internal"

type aiWorkflowEdgeDao struct {
	*internal.AiWorkflowEdgeDao
}

var (
	AiWorkflowEdge = aiWorkflowEdgeDao{internal.NewAiWorkflowEdgeDao()}
)