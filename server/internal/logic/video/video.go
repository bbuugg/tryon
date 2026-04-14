package video

import (
	"context"
	"server/internal/consts"
	"server/internal/dao"
	"server/internal/dto"
	"server/internal/logic/aitask"
	"server/internal/model/entity"
	"server/internal/service"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/google/uuid"
)

type sVideo struct{}

func init() {
	service.RegisterVideo(New())
}

func New() *sVideo {
	return &sVideo{}
}

func (s *sVideo) CharacterList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error) {
	m := dao.VideoCharacter.Ctx(ctx)
	if in.ProjectNo != "" {
		m = m.Where("project_no", in.ProjectNo)
	}
	result, err := m.All()
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoAssetOutput, 0, len(result))
	for _, record := range result {
		m := record.Map()
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       g.NewVar(m[dao.VideoCharacter.Columns().CharacterNo]).String(),
			ProjectNo:     g.NewVar(m["project_no"]).String(),
			Name:          g.NewVar(m[dao.VideoCharacter.Columns().Name]).String(),
			CoverImageUrl: g.NewVar(m[dao.VideoCharacter.Columns().CoverImageUrl]).String(),
			Prompt:        g.NewVar(m[dao.VideoCharacter.Columns().Prompt]).String(),
			Tags:          strings.Split(g.NewVar(m[dao.VideoCharacter.Columns().Tags]).String(), ","),
		})
	}
	return out, nil
}

func (s *sVideo) SceneList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error) {
	m := dao.VideoScene.Ctx(ctx)
	if in.ProjectNo != "" {
		m = m.Where("project_no", in.ProjectNo)
	}
	result, err := m.All()
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoAssetOutput, 0, len(result))
	for _, record := range result {
		m := record.Map()
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       g.NewVar(m[dao.VideoScene.Columns().SceneNo]).String(),
			ProjectNo:     g.NewVar(m["project_no"]).String(),
			Name:          g.NewVar(m[dao.VideoScene.Columns().Name]).String(),
			CoverImageUrl: g.NewVar(m[dao.VideoScene.Columns().CoverImageUrl]).String(),
			Prompt:        g.NewVar(m[dao.VideoScene.Columns().Prompt]).String(),
			Tags:          strings.Split(g.NewVar(m[dao.VideoScene.Columns().Tags]).String(), ","),
		})
	}
	return out, nil
}

func (s *sVideo) ProjectDetail(ctx context.Context, projectNo string) (out *dto.VideoProjectOutput, err error) {
	record, err := dao.VideoProject.Ctx(ctx).Where(dao.VideoProject.Columns().ProjectNo, projectNo).One()
	if err != nil {
		return nil, gerror.Wrap(err, "获取视频详情失败")
	}
	if record.IsEmpty() {
		return nil, gerror.New("视频不存在")
	}
	projectMap := record.Map()

	result, err := dao.VideoShot.Ctx(ctx).
		Where(dao.VideoShot.Columns().ProjectNo, projectNo).
		OrderAsc(dao.VideoShot.Columns().FrameMs).
		OrderAsc(dao.VideoShot.Columns().SortOrder).
		All()
	if err != nil {
		return nil, gerror.Wrap(err, "获取视频镜头失败")
	}

	shots := make([]*dto.VideoShotOutput, 0, len(result))
	for _, record := range result {
		m := record.Map()
		shots = append(shots, &dto.VideoShotOutput{
			ShotId:           g.NewVar(m[dao.VideoShot.Columns().ShotNo]).String(),
			Name:             g.NewVar(m[dao.VideoShot.Columns().Name]).String(),
			FrameMs:          g.NewVar(m[dao.VideoShot.Columns().FrameMs]).Int(),
			DurationMs:       g.NewVar(m[dao.VideoShot.Columns().DurationMs]).Int(),
			CharacterNo:      g.NewVar(m[dao.VideoShot.Columns().CharacterNo]).String(),
			SceneNo:          g.NewVar(m[dao.VideoShot.Columns().SceneNo]).String(),
			Lens:             g.NewVar(m[dao.VideoShot.Columns().Lens]).String(),
			CameraMovement:   g.NewVar(m[dao.VideoShot.Columns().CameraMovement]).String(),
			Prompt:           g.NewVar(m[dao.VideoShot.Columns().Prompt]).String(),
			Narration:        g.NewVar(m[dao.VideoShot.Columns().Narration]).String(),
			SnapshotStatus:   g.NewVar(m[dao.VideoShot.Columns().SnapshotStatus]).String(),
			SnapshotImageUrl: g.NewVar(m[dao.VideoShot.Columns().SnapshotImageUrl]).String(),
		})
	}

	return &dto.VideoProjectOutput{
		ProjectNo:       g.NewVar(projectMap[dao.VideoProject.Columns().ProjectNo]).String(),
		Name:            g.NewVar(projectMap[dao.VideoProject.Columns().Name]).String(),
		Description:     g.NewVar(projectMap[dao.VideoProject.Columns().Description]).String(),
		Status:          g.NewVar(projectMap[dao.VideoProject.Columns().Status]).String(),
		AspectRatio:     g.NewVar(projectMap[dao.VideoProject.Columns().AspectRatio]).String(),
		TotalDurationMs: g.NewVar(projectMap[dao.VideoProject.Columns().TotalDurationMs]).Int(),
		CoverImageUrl:   g.NewVar(projectMap[dao.VideoProject.Columns().CoverImageUrl]).String(),
		Shots:           shots,
	}, nil
}

func (s *sVideo) ProjectSave(ctx context.Context, in dto.VideoProjectSaveInput) (out *dto.VideoProjectOutput, err error) {
	if in.ProjectNo == "" {
		in.ProjectNo = uuid.New().String()
	}

	now := gtime.Now()
	totalDurationMs := 0
	for _, shot := range in.Shots {
		if shot.FrameMs+shot.DurationMs > totalDurationMs {
			totalDurationMs = shot.FrameMs + shot.DurationMs
		}
	}
	if len(in.Shots) == 0 && in.ProjectNo != "" {
		result, err := dao.VideoShot.Ctx(ctx).
			Where(dao.VideoShot.Columns().ProjectNo, in.ProjectNo).
			All()
		if err != nil {
			return nil, err
		}
		for _, record := range result {
			m := record.Map()
			frameMs := g.NewVar(m[dao.VideoShot.Columns().FrameMs]).Int()
			durationMs := g.NewVar(m[dao.VideoShot.Columns().DurationMs]).Int()
			if frameMs+durationMs > totalDurationMs {
				totalDurationMs = frameMs + durationMs
			}
		}
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// Save Project
		_, err := dao.VideoProject.Ctx(ctx).TX(tx).Replace(g.Map{
			dao.VideoProject.Columns().ProjectNo:       in.ProjectNo,
			dao.VideoProject.Columns().UserId:          in.UserId,
			dao.VideoProject.Columns().Name:            in.Name,
			dao.VideoProject.Columns().Description:     in.Description,
			dao.VideoProject.Columns().AspectRatio:     in.AspectRatio,
			dao.VideoProject.Columns().Status:          "draft",
			dao.VideoProject.Columns().TotalDurationMs: totalDurationMs,
			dao.VideoProject.Columns().UpdatedAt:       now,
		})
		if err != nil {
			return err
		}

		if len(in.Shots) > 0 {
			// Delete old shots
			_, err = dao.VideoShot.Ctx(ctx).TX(tx).Where(dao.VideoShot.Columns().ProjectNo, in.ProjectNo).Delete()
			if err != nil {
				return err
			}

			// Insert new shots
			for i, shot := range in.Shots {
				shotId := shot.ShotId
				if shotId == "" {
					shotId = uuid.New().String()
				}
				_, err = dao.VideoShot.Ctx(ctx).TX(tx).InsertIgnore(g.Map{
					dao.VideoShot.Columns().ShotNo:         shotId,
					dao.VideoShot.Columns().ProjectNo:      in.ProjectNo,
					dao.VideoShot.Columns().Name:           shot.Name,
					dao.VideoShot.Columns().FrameMs:        shot.FrameMs,
					dao.VideoShot.Columns().DurationMs:     shot.DurationMs,
					dao.VideoShot.Columns().CharacterNo:    shot.CharacterNo,
					dao.VideoShot.Columns().SceneNo:        shot.SceneNo,
					dao.VideoShot.Columns().Lens:           shot.Lens,
					dao.VideoShot.Columns().CameraMovement: shot.CameraMovement,
					dao.VideoShot.Columns().Prompt:         shot.Prompt,
					dao.VideoShot.Columns().Narration:      shot.Narration,
					dao.VideoShot.Columns().SnapshotStatus: "idle",
					dao.VideoShot.Columns().SortOrder:      i,
					dao.VideoShot.Columns().CreatedAt:      now,
					dao.VideoShot.Columns().UpdatedAt:      now,
				})
				if err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.ProjectDetail(ctx, in.ProjectNo)
}

func (s *sVideo) ShotCreate(ctx context.Context, in dto.VideoShotCreateInput) (out *dto.VideoShotOutput, err error) {
	shotId := in.ShotId
	if shotId == "" {
		shotId = uuid.New().String()
	}

	now := gtime.Now()
	_, err = dao.VideoShot.Ctx(ctx).Insert(g.Map{
		dao.VideoShot.Columns().ShotNo:         shotId,
		dao.VideoShot.Columns().ProjectNo:      in.ProjectNo,
		dao.VideoShot.Columns().Name:           in.Name,
		dao.VideoShot.Columns().FrameMs:        in.FrameMs,
		dao.VideoShot.Columns().DurationMs:     in.DurationMs,
		dao.VideoShot.Columns().CharacterNo:    in.CharacterNo,
		dao.VideoShot.Columns().SceneNo:        in.SceneNo,
		dao.VideoShot.Columns().Lens:           in.Lens,
		dao.VideoShot.Columns().CameraMovement: in.CameraMovement,
		dao.VideoShot.Columns().Prompt:         in.Prompt,
		dao.VideoShot.Columns().Narration:      in.Narration,
		dao.VideoShot.Columns().SnapshotStatus: "idle",
		dao.VideoShot.Columns().SortOrder:      in.FrameMs,
		dao.VideoShot.Columns().CreatedAt:      now,
		dao.VideoShot.Columns().UpdatedAt:      now,
	})
	if err != nil {
		return nil, err
	}
	_ = s.updateProjectTotalDuration(ctx, in.ProjectNo)

	record, err := dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotId).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	m := record.Map()
	return &dto.VideoShotOutput{
		ShotId:           g.NewVar(m[dao.VideoShot.Columns().ShotNo]).String(),
		Name:             g.NewVar(m[dao.VideoShot.Columns().Name]).String(),
		FrameMs:          g.NewVar(m[dao.VideoShot.Columns().FrameMs]).Int(),
		DurationMs:       g.NewVar(m[dao.VideoShot.Columns().DurationMs]).Int(),
		CharacterNo:      g.NewVar(m[dao.VideoShot.Columns().CharacterNo]).String(),
		SceneNo:          g.NewVar(m[dao.VideoShot.Columns().SceneNo]).String(),
		Lens:             g.NewVar(m[dao.VideoShot.Columns().Lens]).String(),
		CameraMovement:   g.NewVar(m[dao.VideoShot.Columns().CameraMovement]).String(),
		Prompt:           g.NewVar(m[dao.VideoShot.Columns().Prompt]).String(),
		Narration:        g.NewVar(m[dao.VideoShot.Columns().Narration]).String(),
		SnapshotStatus:   g.NewVar(m[dao.VideoShot.Columns().SnapshotStatus]).String(),
		SnapshotImageUrl: g.NewVar(m[dao.VideoShot.Columns().SnapshotImageUrl]).String(),
	}, nil
}

func (s *sVideo) ShotUpdate(ctx context.Context, in dto.VideoShotUpdateInput) (out *dto.VideoShotOutput, err error) {
	_, err = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, in.ShotId).Data(g.Map{
		dao.VideoShot.Columns().Name:           in.Name,
		dao.VideoShot.Columns().FrameMs:        in.FrameMs,
		dao.VideoShot.Columns().DurationMs:     in.DurationMs,
		dao.VideoShot.Columns().CharacterNo:    in.CharacterNo,
		dao.VideoShot.Columns().SceneNo:        in.SceneNo,
		dao.VideoShot.Columns().Lens:           in.Lens,
		dao.VideoShot.Columns().CameraMovement: in.CameraMovement,
		dao.VideoShot.Columns().Prompt:         in.Prompt,
		dao.VideoShot.Columns().Narration:      in.Narration,
		dao.VideoShot.Columns().SortOrder:      in.FrameMs,
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}
	_ = s.updateProjectTotalDurationByShot(ctx, in.ShotId)

	record, err := dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, in.ShotId).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	m := record.Map()
	return &dto.VideoShotOutput{
		ShotId:           g.NewVar(m[dao.VideoShot.Columns().ShotNo]).String(),
		Name:             g.NewVar(m[dao.VideoShot.Columns().Name]).String(),
		FrameMs:          g.NewVar(m[dao.VideoShot.Columns().FrameMs]).Int(),
		DurationMs:       g.NewVar(m[dao.VideoShot.Columns().DurationMs]).Int(),
		CharacterNo:      g.NewVar(m[dao.VideoShot.Columns().CharacterNo]).String(),
		SceneNo:          g.NewVar(m[dao.VideoShot.Columns().SceneNo]).String(),
		Lens:             g.NewVar(m[dao.VideoShot.Columns().Lens]).String(),
		CameraMovement:   g.NewVar(m[dao.VideoShot.Columns().CameraMovement]).String(),
		Prompt:           g.NewVar(m[dao.VideoShot.Columns().Prompt]).String(),
		Narration:        g.NewVar(m[dao.VideoShot.Columns().Narration]).String(),
		SnapshotStatus:   g.NewVar(m[dao.VideoShot.Columns().SnapshotStatus]).String(),
		SnapshotImageUrl: g.NewVar(m[dao.VideoShot.Columns().SnapshotImageUrl]).String(),
	}, nil
}

func (s *sVideo) ShotDelete(ctx context.Context, in dto.VideoShotDeleteInput) (err error) {
	_, err = dao.VideoShot.Ctx(ctx).
		Where(dao.VideoShot.Columns().ProjectNo, in.ProjectNo).
		Where(dao.VideoShot.Columns().ShotNo, in.ShotId).
		Delete()
	if err != nil {
		return err
	}
	return s.updateProjectTotalDuration(ctx, in.ProjectNo)
}

func (s *sVideo) updateProjectTotalDurationByShot(ctx context.Context, shotId string) error {
	record, err := dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotId).One()
	if err != nil || record.IsEmpty() {
		return err
	}
	projectNo := g.NewVar(record.Map()[dao.VideoShot.Columns().ProjectNo]).String()
	if projectNo == "" {
		return nil
	}
	return s.updateProjectTotalDuration(ctx, projectNo)
}

func (s *sVideo) updateProjectTotalDuration(ctx context.Context, projectNo string) error {
	if projectNo == "" {
		return nil
	}
	result, err := dao.VideoShot.Ctx(ctx).
		Where(dao.VideoShot.Columns().ProjectNo, projectNo).
		All()
	if err != nil {
		return err
	}
	totalDurationMs := 0
	for _, record := range result {
		m := record.Map()
		frameMs := g.NewVar(m[dao.VideoShot.Columns().FrameMs]).Int()
		durationMs := g.NewVar(m[dao.VideoShot.Columns().DurationMs]).Int()
		if frameMs+durationMs > totalDurationMs {
			totalDurationMs = frameMs + durationMs
		}
	}
	_, err = dao.VideoProject.Ctx(ctx).
		Where(dao.VideoProject.Columns().ProjectNo, projectNo).
		Data(g.Map{
			dao.VideoProject.Columns().TotalDurationMs: totalDurationMs,
			dao.VideoProject.Columns().UpdatedAt:       gtime.Now(),
		}).Update()
	return err
}

func (s *sVideo) ShotSnapshotCreate(ctx context.Context, in dto.VideoSnapshotCreateInput) (out *dto.VideoSnapshotCreateOutput, err error) {
	// 1. Create task record
	taskNo, err := service.AiTask().CreateTaskRecord(ctx, consts.AiTaskTypeVideoSnapshot, in.UserId, g.Map{
		"shot_id":         in.ShotId,
		"project_no":      in.ProjectNo,
		"prompt":          in.Prompt,
		"lens":            in.Lens,
		"camera_movement": in.CameraMovement,
	})

	if err != nil {
		return nil, gerror.Wrap(err, "创建视频快照任务失败")
	}

	// 2. Update status to pending in video shot table and store task id
	_, err = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, in.ShotId).Data(g.Map{
		dao.VideoShot.Columns().SnapshotStatus: "pending",
		dao.VideoShot.Columns().SnapshotTaskId: taskNo,
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}

	// 3. Publish to MQ; fallback to local execution if MQ is unavailable
	if err := service.AiTask().PublishTask(ctx, taskNo); err != nil {
		g.Log().Warningf(ctx, "Publish task failed, fallback to local handler: %v", err)
		go func(task string) {
			_ = HandleVideoSnapshot(context.Background(), task)
		}(taskNo)
	}

	return &dto.VideoSnapshotCreateOutput{
		ShotId:         in.ShotId,
		SnapshotStatus: "pending",
	}, nil
}

func (s *sVideo) pollVideoTaskStatus(ctx context.Context, shotNo string, taskId string, provider *entity.AiProvider) {
	maxRetries := 60 // 5 minutes at 5s interval
	interval := 5 * time.Second

	for i := 0; i < maxRetries; i++ {
		time.Sleep(interval)

		result, err := aitask.FetchStatus(ctx, taskId, provider)
		if err != nil {
			g.Log().Errorf(ctx, "polling video task %s failed: %v", taskId, err)
			_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(g.Map{
				dao.VideoShot.Columns().SnapshotStatus: "failed",
				dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
			}).Update()
			return
		}

		if result.Finished {
			if result.Error != nil {
				g.Log().Errorf(ctx, "video task %s finished with error: %v", taskId, result.Error)
				_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(g.Map{
					dao.VideoShot.Columns().SnapshotStatus: "failed",
					dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
				}).Update()
				return
			}

			// Success
			_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(g.Map{
				dao.VideoShot.Columns().SnapshotStatus:   "succeeded",
				dao.VideoShot.Columns().SnapshotImageUrl: result.ResultURL,
				dao.VideoShot.Columns().UpdatedAt:        gtime.Now(),
			}).Update()
			return
		}
	}

	// Timeout
	g.Log().Errorf(ctx, "polling video task %s timed out", taskId)
	_, _ = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, shotNo).Data(g.Map{
		dao.VideoShot.Columns().SnapshotStatus: "failed",
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}).Update()
}

func (s *sVideo) ProjectList(ctx context.Context, in dto.VideoProjectListInput) (out []*dto.VideoProjectOutput, err error) {
	m := dao.VideoProject.Ctx(ctx).Where(dao.VideoProject.Columns().UserId, in.UserId)
	result, err := m.OrderDesc(dao.VideoProject.Columns().CreatedAt).All()
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoProjectOutput, 0, len(result))
	for _, record := range result {
		m := record.Map()
		out = append(out, &dto.VideoProjectOutput{
			ProjectNo:       g.NewVar(m[dao.VideoProject.Columns().ProjectNo]).String(),
			Name:            g.NewVar(m[dao.VideoProject.Columns().Name]).String(),
			Description:     g.NewVar(m[dao.VideoProject.Columns().Description]).String(),
			Status:          g.NewVar(m[dao.VideoProject.Columns().Status]).String(),
			AspectRatio:     g.NewVar(m[dao.VideoProject.Columns().AspectRatio]).String(),
			TotalDurationMs: g.NewVar(m[dao.VideoProject.Columns().TotalDurationMs]).Int(),
			CoverImageUrl:   g.NewVar(m[dao.VideoProject.Columns().CoverImageUrl]).String(),
		})
	}
	return out, nil
}

func (s *sVideo) ProjectCreate(ctx context.Context, in dto.VideoProjectCreateInput) (out *dto.VideoProjectOutput, err error) {
	projectNo := uuid.New().String()
	now := gtime.Now()

	_, err = dao.VideoProject.Ctx(ctx).Insert(g.Map{
		dao.VideoProject.Columns().ProjectNo:       projectNo,
		dao.VideoProject.Columns().UserId:          in.UserId,
		dao.VideoProject.Columns().Name:            in.Name,
		dao.VideoProject.Columns().AspectRatio:     in.AspectRatio,
		dao.VideoProject.Columns().Status:          "draft",
		dao.VideoProject.Columns().TotalDurationMs: 0,
		dao.VideoProject.Columns().CreatedAt:       now,
		dao.VideoProject.Columns().UpdatedAt:       now,
	})
	if err != nil {
		return nil, err
	}

	return s.ProjectDetail(ctx, projectNo)
}

func (s *sVideo) ProjectDelete(ctx context.Context, projectNo string) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = dao.VideoProject.Ctx(ctx).TX(tx).Where(dao.VideoProject.Columns().ProjectNo, projectNo).Delete()
		if err != nil {
			return err
		}
		_, err = dao.VideoShot.Ctx(ctx).TX(tx).Where(dao.VideoShot.Columns().ProjectNo, projectNo).Delete()
		return err
	})
}

func (s *sVideo) AssetSave(ctx context.Context, in dto.VideoAssetSaveInput) (out *dto.VideoAssetOutput, err error) {
	pkField := dao.VideoCharacter.Columns().CharacterNo
	if in.Type == "scene" {
		pkField = dao.VideoScene.Columns().SceneNo
	}

	if in.AssetNo == "" {
		in.AssetNo = uuid.New().String()
	}

	data := g.Map{
		pkField:                                    in.AssetNo,
		"project_no":                               in.ProjectNo,
		dao.VideoCharacter.Columns().Name:          in.Name,
		dao.VideoCharacter.Columns().Description:   in.Description,
		dao.VideoCharacter.Columns().CoverImageUrl: in.CoverImage,
		dao.VideoCharacter.Columns().Prompt:        in.Prompt,
		dao.VideoCharacter.Columns().Tags:          strings.Join(in.Tags, ","),
		dao.VideoCharacter.Columns().UpdatedAt:     gtime.Now(),
	}

	if in.Type == "scene" {
		data = g.Map{
			dao.VideoScene.Columns().SceneNo:       in.AssetNo,
			"project_no":                           in.ProjectNo,
			dao.VideoScene.Columns().Name:          in.Name,
			dao.VideoScene.Columns().Description:   in.Description,
			dao.VideoScene.Columns().CoverImageUrl: in.CoverImage,
			dao.VideoScene.Columns().Prompt:        in.Prompt,
			dao.VideoScene.Columns().Tags:          strings.Join(in.Tags, ","),
			dao.VideoScene.Columns().UpdatedAt:     gtime.Now(),
		}
		_, err = dao.VideoScene.Ctx(ctx).Replace(data)
	} else {
		_, err = dao.VideoCharacter.Ctx(ctx).Replace(data)
	}
	if err != nil {
		return nil, err
	}

	return &dto.VideoAssetOutput{
		AssetNo:       in.AssetNo,
		ProjectNo:     in.ProjectNo,
		Name:          in.Name,
		CoverImageUrl: in.CoverImage,
		Prompt:        in.Prompt,
		Tags:          in.Tags,
	}, nil
}

func (s *sVideo) AssetDelete(ctx context.Context, assetType string, assetNo string) (err error) {
	if assetType == "scene" {
		_, err = dao.VideoScene.Ctx(ctx).Where(dao.VideoScene.Columns().SceneNo, assetNo).Delete()
	} else {
		_, err = dao.VideoCharacter.Ctx(ctx).Where(dao.VideoCharacter.Columns().CharacterNo, assetNo).Delete()
	}
	return err
}
