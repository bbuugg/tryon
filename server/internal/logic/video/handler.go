package video

import (
	"context"
	"encoding/json"
	"math"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/logic/aitask"
	"server/internal/service"
	"strings"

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
	shotPrompt := g.NewVar(shotMap[dao.VideoShot.Columns().Prompt]).String()
	characterNo := g.NewVar(shotMap[dao.VideoShot.Columns().CharacterNo]).String()
	sceneNo := g.NewVar(shotMap[dao.VideoShot.Columns().SceneNo]).String()
	projectNo := g.NewVar(shotMap[dao.VideoShot.Columns().ProjectNo]).String()
	durationMs := g.NewVar(shotMap[dao.VideoShot.Columns().DurationMs]).Int()

	// Resolve character/scene context for prompt enrichment
	var extraSegments []string
	if characterNo != "" {
		if charRecord, err := dao.VideoCharacter.Ctx(ctx).Where(dao.VideoCharacter.Columns().CharacterNo, characterNo).One(); err == nil && !charRecord.IsEmpty() {
			charMap := charRecord.Map()
			charName := g.NewVar(charMap[dao.VideoCharacter.Columns().Name]).String()
			charPrompt := g.NewVar(charMap[dao.VideoCharacter.Columns().Prompt]).String()
			segment := strings.TrimSpace(strings.Join([]string{charName, charPrompt}, " "))
			if segment != "" {
				extraSegments = append(extraSegments, "角色: "+segment)
			}
		}
	}
	if sceneNo != "" {
		if sceneRecord, err := dao.VideoScene.Ctx(ctx).Where(dao.VideoScene.Columns().SceneNo, sceneNo).One(); err == nil && !sceneRecord.IsEmpty() {
			sceneMap := sceneRecord.Map()
			sceneName := g.NewVar(sceneMap[dao.VideoScene.Columns().Name]).String()
			scenePrompt := g.NewVar(sceneMap[dao.VideoScene.Columns().Prompt]).String()
			segment := strings.TrimSpace(strings.Join([]string{sceneName, scenePrompt}, " "))
			if segment != "" {
				extraSegments = append(extraSegments, "场景: "+segment)
			}
		}
	}
	if len(extraSegments) > 0 {
		if shotPrompt == "" {
			shotPrompt = strings.Join(extraSegments, "\n")
		} else {
			shotPrompt = strings.TrimSpace(strings.Join(append([]string{shotPrompt}, extraSegments...), "\n"))
		}
	}

	// Resolve project aspect ratio
	aspectRatio := ""
	if projectNo != "" {
		if projectRecord, err := dao.VideoProject.Ctx(ctx).Where(dao.VideoProject.Columns().ProjectNo, projectNo).One(); err == nil && !projectRecord.IsEmpty() {
			aspectRatio = g.NewVar(projectRecord.Map()[dao.VideoProject.Columns().AspectRatio]).String()
		}
	}

	// 1. Resolve provider and model
	provider, modelItem, err := resolveVideoProvider(ctx)
	if err != nil {
		return err
	}

	// 2. Trigger generation
	extraParams := map[string]interface{}{
		"lens":           g.NewVar(shotMap[dao.VideoShot.Columns().Lens]).String(),
		"cameraMovement": g.NewVar(shotMap[dao.VideoShot.Columns().CameraMovement]).String(),
	}
	if durationMs > 0 {
		seconds := int64(math.Ceil(float64(durationMs) / 1000.0))
		if seconds < 1 {
			seconds = 1
		}
		extraParams["duration"] = seconds
	}
	if aspectRatio != "" {
		extraParams["ratio"] = aspectRatio
	}

	result, err := aitask.Execute(ctx, &aitask.TaskRequest{
		Type:        consts.AiTaskTypeVideoSnapshot,
		TaskNo:      taskNo,
		Prompt:      shotPrompt,
		ExtraParams: extraParams,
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
