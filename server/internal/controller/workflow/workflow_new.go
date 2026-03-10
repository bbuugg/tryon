package workflow

import "server/api/workflow"

type ControllerV1 struct{}

func NewV1() workflow.IWorkflowV1 {
	return &ControllerV1{}
}