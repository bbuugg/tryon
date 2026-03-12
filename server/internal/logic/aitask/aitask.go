package aitask

import (
	"context"
	"encoding/json"
	"server/internal/dao"
	"server/internal/model/entity"
	"server/internal/service"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type sAiTask struct{}

func New() *sAiTask {
	return &sAiTask{}
}

func init() {
	service.RegisterAiTask(New())
}

// CreateTask creates a new AI task in the database and publishes it to MQ.
func (s *sAiTask) CreateTask(ctx context.Context, taskType string, userId string, params interface{}) (taskNo string, err error) {
	taskNo, err = s.CreateTaskRecord(ctx, taskType, userId, params)
	if err != nil {
		return "", err
	}

	err = PublishTask(ctx, taskNo)
	if err != nil {
		// Log error but the task is already in DB
		g.Log().Errorf(ctx, "Failed to publish task %s: %v", taskNo, err)
	}

	return taskNo, nil
}

// CreateTaskRecord creates a new AI task in the database without publishing to MQ.
func (s *sAiTask) CreateTaskRecord(ctx context.Context, taskType string, userId string, params interface{}) (taskNo string, err error) {
	// Check if taskNo is already provided in params (as a map)
	if m, ok := params.(g.Map); ok {
		if v, exists := m["task_no"]; exists {
			taskNo = g.NewVar(v).String()
		}
	}
	if m, ok := params.(map[string]interface{}); ok {
		if v, exists := m["task_no"]; exists {
			taskNo = v.(string)
		}
	}

	if taskNo == "" {
		taskNo = generateTaskNo(taskType)
	}
	paramsJson, _ := json.Marshal(params)
	cols := dao.AiTask.Columns()
	now := gtime.Now()

	_, err = dao.AiTask.Ctx(ctx).Data(g.Map{
		cols.TaskNo:     taskNo,
		cols.UserId:     userId,
		cols.TaskType:   taskType,
		cols.Status:     "pending",
		cols.ParamsJson: string(paramsJson),
		cols.CreatedAt:  now,
		cols.UpdatedAt:  now,
	}).Insert()

	if err != nil {
		return "", err
	}

	return taskNo, nil
}

// GetTask retrieves a task by its task number.
func (s *sAiTask) GetTask(ctx context.Context, taskNo string) (*entity.AiTask, error) {
	var task *entity.AiTask
	record, err := dao.AiTask.Ctx(ctx).Where("task_no", taskNo).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	err = record.Struct(&task)
	return task, err
}

// PublishTask publishes an AI task to the message queue.
func (s *sAiTask) PublishTask(ctx context.Context, taskNo string) error {
	return PublishTask(ctx, taskNo)
}

// UpdateTaskStatus updates the status and result of a task.
func (s *sAiTask) UpdateTaskStatus(ctx context.Context, taskNo string, status string, result interface{}, failReason string) error {
	updateData := g.Map{
		"status":     status,
		"updated_at": gtime.Now(),
	}

	if result != nil {
		resultJson, _ := json.Marshal(result)
		updateData["result_json"] = string(resultJson)
	}

	if failReason != "" {
		updateData["fail_reason"] = failReason
	}

	if status == "succeeded" || status == "failed" {
		updateData["finished_at"] = gtime.Now()
	}

	_, err := dao.AiTask.Ctx(ctx).
		Where(dao.AiTask.Columns().TaskNo, taskNo).
		Data(updateData).
		Update()
	return err
}

func generateTaskNo(taskType string) string {
	return strings.ReplaceAll(uuid.New().String(), "-", "")
}
