package video

import (
	"context"
	"fmt"
	"server/internal/dao"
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
	m := dao.VideoCharacter.Ctx(ctx)
	if in.UserId != "" {
		m = m.Where(dao.VideoCharacter.Columns().UserId, in.UserId)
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
			Name:          g.NewVar(m[dao.VideoCharacter.Columns().Name]).String(),
			CoverImageUrl: g.NewVar(m[dao.VideoCharacter.Columns().CoverImageUrl]).String(),
			Prompt:        g.NewVar(m[dao.VideoCharacter.Columns().Prompt]).String(),
			Tags:          strings.Split(g.NewVar(m[dao.VideoCharacter.Columns().Tags]).String(), ","),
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
	m := dao.VideoScene.Ctx(ctx)
	if in.UserId != "" {
		m = m.Where(dao.VideoScene.Columns().UserId, in.UserId)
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
			Name:          g.NewVar(m[dao.VideoScene.Columns().Name]).String(),
			CoverImageUrl: g.NewVar(m[dao.VideoScene.Columns().CoverImageUrl]).String(),
			Prompt:        g.NewVar(m[dao.VideoScene.Columns().Prompt]).String(),
			Tags:          strings.Split(g.NewVar(m[dao.VideoScene.Columns().Tags]).String(), ","),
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
	record, err := dao.VideoProject.Ctx(ctx).Where(dao.VideoProject.Columns().ProjectNo, projectNo).One()
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, nil
	}
	projectMap := record.Map()

	result, err := dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ProjectNo, projectNo).OrderAsc(dao.VideoShot.Columns().SortOrder).All()
	if err != nil {
		return nil, err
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

		// Delete old shots
		_, err = dao.VideoShot.Ctx(ctx).TX(tx).Where(dao.VideoShot.Columns().ProjectNo, in.ProjectNo).Delete()
		if err != nil {
			return err
		}

		// Insert new shots
		for i, shot := range in.Shots {
			_, err = dao.VideoShot.Ctx(ctx).TX(tx).Insert(g.Map{
				dao.VideoShot.Columns().ShotNo:            shot.ShotId,
				dao.VideoShot.Columns().ProjectNo:         in.ProjectNo,
				dao.VideoShot.Columns().Name:              shot.Name,
				dao.VideoShot.Columns().FrameMs:           shot.FrameMs,
				dao.VideoShot.Columns().DurationMs:        shot.DurationMs,
				dao.VideoShot.Columns().CharacterNo:       shot.CharacterNo,
				dao.VideoShot.Columns().SceneNo:           shot.SceneNo,
				dao.VideoShot.Columns().Lens:              shot.Lens,
				dao.VideoShot.Columns().CameraMovement:    shot.CameraMovement,
				dao.VideoShot.Columns().Prompt:             shot.Prompt,
				dao.VideoShot.Columns().Narration:          shot.Narration,
				dao.VideoShot.Columns().SnapshotStatus:    "idle",
				dao.VideoShot.Columns().SortOrder:         i,
				dao.VideoShot.Columns().CreatedAt:         now,
				dao.VideoShot.Columns().UpdatedAt:         now,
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
	_, err = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, in.ShotId).Data(g.Map{
		dao.VideoShot.Columns().SnapshotStatus: "pending",
		dao.VideoShot.Columns().UpdatedAt:      gtime.Now(),
	}).Update()
	if err != nil {
		return nil, err
	}

	// 2. Simulate AI generation
	snapshotUrl := fmt.Sprintf("/api/video/snapshot/mock/%s.jpg", grand.S(10))

	_, err = dao.VideoShot.Ctx(ctx).Where(dao.VideoShot.Columns().ShotNo, in.ShotId).Data(g.Map{
		dao.VideoShot.Columns().SnapshotStatus:    "succeeded",
		dao.VideoShot.Columns().SnapshotImageUrl: snapshotUrl,
		dao.VideoShot.Columns().UpdatedAt:         gtime.Now(),
	}).Update()

	return &dto.VideoSnapshotCreateOutput{
		ShotId:           in.ShotId,
		SnapshotStatus:   "succeeded",
		SnapshotImageUrl: snapshotUrl,
	}, nil
}

func (s *sVideo) ProjectList(ctx context.Context, in dto.VideoProjectListInput) (out []*dto.VideoProjectOutput, err error) {
	m := dao.VideoProject.Ctx(ctx)
	if in.UserId != "" {
		m = m.Where(dao.VideoProject.Columns().UserId, in.UserId)
	}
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
	projectNo := "PROJ-" + grand.S(8)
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
		prefix := "CHAR-"
		if in.Type == "scene" {
			prefix = "SCENE-"
		}
		in.AssetNo = prefix + grand.S(8)
	}

	data := g.Map{
		pkField:                        in.AssetNo,
		dao.VideoCharacter.Columns().UserId:         in.UserId,
		dao.VideoCharacter.Columns().Name:           in.Name,
		dao.VideoCharacter.Columns().Description:    in.Description,
		dao.VideoCharacter.Columns().CoverImageUrl:  in.CoverImage,
		dao.VideoCharacter.Columns().Prompt:         in.Prompt,
		dao.VideoCharacter.Columns().Tags:           strings.Join(in.Tags, ","),
		dao.VideoCharacter.Columns().UpdatedAt:      gtime.Now(),
	}

	if in.Type == "scene" {
		data = g.Map{
			dao.VideoScene.Columns().SceneNo:         in.AssetNo,
			dao.VideoScene.Columns().UserId:          in.UserId,
			dao.VideoScene.Columns().Name:            in.Name,
			dao.VideoScene.Columns().Description:     in.Description,
			dao.VideoScene.Columns().CoverImageUrl:  in.CoverImage,
			dao.VideoScene.Columns().Prompt:          in.Prompt,
			dao.VideoScene.Columns().Tags:            strings.Join(in.Tags, ","),
			dao.VideoScene.Columns().UpdatedAt:       gtime.Now(),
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
