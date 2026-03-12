package video

import (
	"context"
	"fmt"
	"server/internal/dto"
	"server/internal/service"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/grand"
)

type sVideo struct{}

func init() {
	service.RegisterVideo(New())
}

func New() *sVideo {
	return &sVideo{}
}

func (s *sVideo) CharacterList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error) {
	var list []gdb.Value
	// If DAO exists, use dao.VideoCharacter.Ctx(ctx).Where(...)
	// Fallback to direct DB query since we can't generate DAO here
	m := g.DB().Model("video_character").Ctx(ctx)
	if in.UserId != "" {
		m = m.Where("user_id", in.UserId)
	}
	err = m.Scan(&list)
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoAssetOutput, 0, len(list))
	for _, item := range list {
		m := item.Map()
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       g.NewVar(m["character_no"]).String(),
			Name:          g.NewVar(m["name"]).String(),
			CoverImageUrl: g.NewVar(m["cover_image_url"]).String(),
			Prompt:        g.NewVar(m["prompt"]).String(),
			Tags:          strings.Split(g.NewVar(m["tags"]).String(), ","),
		})
	}

	// Add mock data if empty for demo purposes
	if len(out) == 0 {
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       "C001",
			Name:          "时尚女性",
			CoverImageUrl: "/assets/demo/character1.jpg",
			Prompt:        "A stylish female model",
			Tags:          []string{"female", "stylish"},
		})
	}

	return out, nil
}

func (s *sVideo) SceneList(ctx context.Context, in dto.VideoAssetInput) (out []*dto.VideoAssetOutput, err error) {
	var list []gdb.Value
	m := g.DB().Model("video_scene").Ctx(ctx)
	if in.UserId != "" {
		m = m.Where("user_id", in.UserId)
	}
	err = m.Scan(&list)
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoAssetOutput, 0, len(list))
	for _, item := range list {
		m := item.Map()
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       g.NewVar(m["scene_no"]).String(),
			Name:          g.NewVar(m["name"]).String(),
			CoverImageUrl: g.NewVar(m["cover_image_url"]).String(),
			Prompt:        g.NewVar(m["prompt"]).String(),
			Tags:          strings.Split(g.NewVar(m["tags"]).String(), ","),
		})
	}

	if len(out) == 0 {
		out = append(out, &dto.VideoAssetOutput{
			AssetNo:       "S001",
			Name:          "都市街道",
			CoverImageUrl: "/assets/demo/scene1.jpg",
			Prompt:        "A busy city street at sunset",
			Tags:          []string{"city", "street"},
		})
	}

	return out, nil
}

func (s *sVideo) ProjectDetail(ctx context.Context, projectNo string) (out *dto.VideoProjectOutput, err error) {
	var projectMap g.Map
	err = g.DB().Model("video_project").Ctx(ctx).Where("project_no", projectNo).Scan(&projectMap)
	if err != nil || projectMap == nil {
		return nil, err
	}

	var shotsList []gdb.Value
	err = g.DB().Model("video_shot").Ctx(ctx).Where("project_no", projectNo).OrderAsc("sort_order").Scan(&shotsList)
	if err != nil {
		return nil, err
	}

	shots := make([]*dto.VideoShotOutput, 0, len(shotsList))
	for _, item := range shotsList {
		m := item.Map()
		shots = append(shots, &dto.VideoShotOutput{
			ShotId:           g.NewVar(m["shot_no"]).String(),
			Name:             g.NewVar(m["name"]).String(),
			FrameMs:          g.NewVar(m["frame_ms"]).Int(),
			DurationMs:       g.NewVar(m["duration_ms"]).Int(),
			CharacterNo:      g.NewVar(m["character_no"]).String(),
			SceneNo:          g.NewVar(m["scene_no"]).String(),
			Lens:             g.NewVar(m["lens"]).String(),
			CameraMovement:   g.NewVar(m["camera_movement"]).String(),
			Prompt:           g.NewVar(m["prompt"]).String(),
			Narration:        g.NewVar(m["narration"]).String(),
			SnapshotStatus:   g.NewVar(m["snapshot_status"]).String(),
			SnapshotImageUrl: g.NewVar(m["snapshot_image_url"]).String(),
		})
	}

	return &dto.VideoProjectOutput{
		ProjectNo:       g.NewVar(projectMap["project_no"]).String(),
		Name:            g.NewVar(projectMap["name"]).String(),
		Description:     g.NewVar(projectMap["description"]).String(),
		Status:          g.NewVar(projectMap["status"]).String(),
		AspectRatio:     g.NewVar(projectMap["aspect_ratio"]).String(),
		TotalDurationMs: g.NewVar(projectMap["total_duration_ms"]).Int(),
		CoverImageUrl:   g.NewVar(projectMap["cover_image_url"]).String(),
		Shots:           shots,
	}, nil
}

func (s *sVideo) ProjectSave(ctx context.Context, in dto.VideoProjectSaveInput) (out *dto.VideoProjectOutput, err error) {
	if in.ProjectNo == "" {
		in.ProjectNo = "PROJ-" + grand.S(8)
	}

	now := gtime.Now()
	totalDurationMs := 0
	for _, shot := range in.Shots {
		if shot.FrameMs+shot.DurationMs > totalDurationMs {
			totalDurationMs = shot.FrameMs + shot.DurationMs
		}
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// Save Project
		_, err := tx.Model("video_project").Ctx(ctx).Replace(g.Map{
			"project_no":        in.ProjectNo,
			"user_id":           in.UserId,
			"name":              in.Name,
			"description":       in.Description,
			"aspect_ratio":      in.AspectRatio,
			"status":            "draft",
			"total_duration_ms": totalDurationMs,
			"updated_at":        now,
		})
		if err != nil {
			return err
		}

		// Delete old shots
		_, err = tx.Model("video_shot").Ctx(ctx).Where("project_no", in.ProjectNo).Delete()
		if err != nil {
			return err
		}

		// Insert new shots
		for i, shot := range in.Shots {
			_, err = tx.Model("video_shot").Ctx(ctx).Insert(g.Map{
				"shot_no":            shot.ShotId,
				"project_no":         in.ProjectNo,
				"name":               shot.Name,
				"frame_ms":           shot.FrameMs,
				"duration_ms":        shot.DurationMs,
				"character_no":       shot.CharacterNo,
				"scene_no":           shot.SceneNo,
				"lens":               shot.Lens,
				"camera_movement":    shot.CameraMovement,
				"prompt":             shot.Prompt,
				"narration":          shot.Narration,
				"snapshot_status":    "idle",
				"sort_order":         i,
				"created_at":         now,
				"updated_at":         now,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.ProjectDetail(ctx, in.ProjectNo)
}

func (s *sVideo) ShotSnapshotCreate(ctx context.Context, in dto.VideoSnapshotCreateInput) (out *dto.VideoSnapshotCreateOutput, err error) {
	// 1. Update status to pending
	_, err = g.DB().Model("video_shot").Ctx(ctx).Where("shot_no", in.ShotId).Data(g.Map{
		"snapshot_status": "pending",
		"updated_at":      gtime.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}

	// 2. Simulate AI generation
	snapshotUrl := fmt.Sprintf("/api/video/snapshot/mock/%s.jpg", grand.S(10))

	_, err = g.DB().Model("video_shot").Ctx(ctx).Where("shot_no", in.ShotId).Data(g.Map{
		"snapshot_status":    "succeeded",
		"snapshot_image_url": snapshotUrl,
		"updated_at":         gtime.Now(),
	}).Update()

	return &dto.VideoSnapshotCreateOutput{
		ShotId:           in.ShotId,
		SnapshotStatus:   "succeeded",
		SnapshotImageUrl: snapshotUrl,
	}, nil
}

func (s *sVideo) ProjectList(ctx context.Context, in dto.VideoProjectListInput) (out []*dto.VideoProjectOutput, err error) {
	var list []gdb.Value
	m := g.DB().Model("video_project").Ctx(ctx)
	if in.UserId != "" {
		m = m.Where("user_id", in.UserId)
	}
	err = m.OrderDesc("created_at").Scan(&list)
	if err != nil {
		return nil, err
	}

	out = make([]*dto.VideoProjectOutput, 0, len(list))
	for _, item := range list {
		m := item.Map()
		out = append(out, &dto.VideoProjectOutput{
			ProjectNo:       g.NewVar(m["project_no"]).String(),
			Name:            g.NewVar(m["name"]).String(),
			Description:     g.NewVar(m["description"]).String(),
			Status:          g.NewVar(m["status"]).String(),
			AspectRatio:     g.NewVar(m["aspect_ratio"]).String(),
			TotalDurationMs: g.NewVar(m["total_duration_ms"]).Int(),
			CoverImageUrl:   g.NewVar(m["cover_image_url"]).String(),
		})
	}
	return out, nil
}

func (s *sVideo) ProjectCreate(ctx context.Context, in dto.VideoProjectCreateInput) (out *dto.VideoProjectOutput, err error) {
	projectNo := "PROJ-" + grand.S(8)
	now := gtime.Now()

	_, err = g.DB().Model("video_project").Ctx(ctx).Insert(g.Map{
		"project_no":        projectNo,
		"user_id":           in.UserId,
		"name":              in.Name,
		"aspect_ratio":      "16:9", // Default
		"status":            "draft",
		"total_duration_ms": 0,
		"created_at":        now,
		"updated_at":        now,
	})
	if err != nil {
		return nil, err
	}

	return s.ProjectDetail(ctx, projectNo)
}

func (s *sVideo) ProjectDelete(ctx context.Context, projectNo string) (err error) {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = tx.Model("video_project").Ctx(ctx).Where("project_no", projectNo).Delete()
		if err != nil {
			return err
		}
		_, err = tx.Model("video_shot").Ctx(ctx).Where("project_no", projectNo).Delete()
		return err
	})
}

func (s *sVideo) AssetSave(ctx context.Context, in dto.VideoAssetSaveInput) (out *dto.VideoAssetOutput, err error) {
	table := "video_character"
	pkField := "character_no"
	if in.Type == "scene" {
		table = "video_scene"
		pkField = "scene_no"
	}

	if in.AssetNo == "" {
		prefix := "CHAR-"
		if in.Type == "scene" {
			prefix = "SCENE-"
		}
		in.AssetNo = prefix + grand.S(8)
	}

	data := g.Map{
		pkField:           in.AssetNo,
		"user_id":         in.UserId,
		"name":            in.Name,
		"description":     in.Description,
		"cover_image_url": in.CoverImage,
		"prompt":          in.Prompt,
		"tags":            strings.Join(in.Tags, ","),
		"updated_at":      gtime.Now(),
	}

	_, err = g.DB().Model(table).Ctx(ctx).Replace(data)
	if err != nil {
		return nil, err
	}

	return &dto.VideoAssetOutput{
		AssetNo:       in.AssetNo,
		Name:          in.Name,
		CoverImageUrl: in.CoverImage,
		Prompt:        in.Prompt,
		Tags:          in.Tags,
	}, nil
}

func (s *sVideo) AssetDelete(ctx context.Context, assetType string, assetNo string) (err error) {
	table := "video_character"
	pkField := "character_no"
	if assetType == "scene" {
		table = "video_scene"
		pkField = "scene_no"
	}
	_, err = g.DB().Model(table).Ctx(ctx).Where(pkField, assetNo).Delete()
	return err
}
