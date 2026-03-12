package aitask

import (
	"context"
	"server/internal/model/entity"
	"strings"
)

// Capability constants for model filtering.
const (
	CapabilityImageEdit     = "image-edit"
	CapabilityImageGenerate = "image-generate"
	CapabilityVideoGenerate = "video-generate"
)

// ImageCapabilities lists capabilities considered valid for image tasks.
var ImageCapabilities = []string{"", CapabilityImageEdit, CapabilityImageGenerate}

type TaskRequest struct {
	Type        string
	TaskNo      string
	Prompt      string
	Negative    string
	ExtraParams map[string]interface{}
}

type TaskResult struct {
	TaskID        string
	Status        string
	ResultURL     string
	ResultName    string
	ResultSummary string
	Finished      bool
	Error         error
}

type AiConnector interface {
	Generate(ctx context.Context, req *TaskRequest, provider *entity.AiProvider, modelItem *entity.AiModel) (*TaskResult, error)
	GetStatus(ctx context.Context, taskID string, provider *entity.AiProvider) (*TaskResult, error)
}

// IsCapabilityMatch checks whether a model's capability matches the required capability.
// For image tasks, empty capability or "image-edit" or "image-generate" are all valid.
// For video tasks, only "video-generate" matches.
func IsCapabilityMatch(modelItem *entity.AiModel, capability string) bool {
	modelCap := strings.ToLower(strings.TrimSpace(modelItem.Capability))
	capability = strings.ToLower(strings.TrimSpace(capability))

	if capability == CapabilityVideoGenerate {
		return modelCap == CapabilityVideoGenerate
	}
	// For image capabilities, empty or image-edit or image-generate are valid
	for _, c := range ImageCapabilities {
		if modelCap == c {
			return true
		}
	}
	return false
}
