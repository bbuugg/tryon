package video

import (
	"context"
	"encoding/json"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/aitask"
	"server/internal/service"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

func init() {
	aitask.RegisterTaskHandler(consts.AiTaskTypeVideoSnapshot, HandleVideoSnapshot)
}

// HandleVideoSnapshot is the entry point for aitask worker to process video snapshot tasks.
func HandleVideoSnapshot(ctx context.Context, taskNo string) error {
	shotNo := taskNo
	taskRecord, err := service.AiTask().GetTask(ctx, taskNo)
	if err != nil {
		return err
	}
	if taskRecord != nil && taskRecord.ParamsJson != "" {
		var params map[string]interface{}
		if json.Unmarshal([]byte(taskRecord.ParamsJson), &params) == nil {
			if v, ok := params["shot_id"]; ok {
				shotNo = g.NewVar(v).String()
			}
		}
	}

	// Find the shot
	record, err := dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).One()
	if err != nil {
		return err
	}
	if record.IsEmpty() {
		// Not a video shot task, or not found.
		// Return nil or error based on whether we want fallback.
		return nil
	}
	shotMap := record.Map()

	// 1. Resolve provider and model
	provider, modelItem, err := resolveVideoProvider(ctx)
	if err != nil {
		return err
	}

	// 2. Trigger generation
	result, err := aitask.Execute(ctx, &aitask.TaskRequest{
		Type:   consts.AiTaskTypeVideoSnapshot,
		TaskNo: taskNo,
		Prompt: g.NewVar(shotMap[dao.VideoShot.Columns().Prompt]).String(),
		ExtraParams: map[string]interface{}{
			"lens":           g.NewVar(shotMap[dao.VideoShot.Columns().Lens]).String(),
			"cameraMovement": g.NewVar(shotMap[dao.VideoShot.Columns().CameraMovement]).String(),
		},
	}, provider.Provider, modelItem)

	if err != nil {
		updateShotStatus(ctx, shotNo, "failed", "", "")
		return err
	}

	// 3. Update snapshot task id
	_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(g.Map{
		dao.VideoShot.Columns().SnapshotTaskId: result.TaskID,
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}).Update()

	// 4. Poll status
	// In a real generic worker, we might want to split polling into a separate "check" task
	// but for now, we follow the previous pattern inside the handler.
	s := &sVideo{}
	s.pollVideoTaskStatus(ctx, shotNo, result.TaskID, provider.Provider)

	return nil
}

func updateShotStatus(ctx context.Context, shotNo string, status string, imageUrl string, taskId string) {
	data := g.Map{
		dao.VideoShot.Columns().SnapshotStatus: status,
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}
	if imageUrl != "" {
		data[dao.VideoShot.Columns().SnapshotImageUrl] = imageUrl
	}
	if taskId != "" {
		data[dao.VideoShot.Columns().SnapshotTaskId] = taskId
	}
	_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(data).Update()
}
