package dto

type VideoAssetInput struct {
	AssetNo   string
	ProjectNo string
}

type VideoAssetOutput struct {
	AssetNo       string   `json:"assetNo"`
	ProjectNo     string   `json:"projectNo"`
	Name          string   `json:"name"`
	CoverImageUrl string   `json:"coverImageUrl"`
	Prompt        string   `json:"prompt"`
	Tags          []string `json:"tags"`
}

type VideoProjectSaveInput struct {
	UserId      string
	ProjectNo   string
	Name        string
	Description string
	AspectRatio string
	Shots       []*VideoShotInput
}

type VideoShotInput struct {
	ShotId         string
	Name           string
	FrameMs        int
	DurationMs     int
	CharacterNo    string
	SceneNo        string
	Lens           string
	CameraMovement string
	Prompt         string
	Narration      string
}

type VideoShotCreateInput struct {
	UserId         string
	ProjectNo      string
	ShotId         string
	Name           string
	FrameMs        int
	DurationMs     int
	CharacterNo    string
	SceneNo        string
	Lens           string
	CameraMovement string
	Prompt         string
	Narration      string
}

type VideoShotUpdateInput struct {
	UserId         string
	ShotId         string
	Name           string
	FrameMs        int
	DurationMs     int
	CharacterNo    string
	SceneNo        string
	Lens           string
	CameraMovement string
	Prompt         string
	Narration      string
}

type VideoShotDeleteInput struct {
	UserId    string
	ProjectNo string
	ShotId    string
}

type VideoProjectOutput struct {
	ProjectNo       string             `json:"projectNo"`
	Name            string             `json:"name"`
	Description     string             `json:"description"`
	Status          string             `json:"status"`
	AspectRatio     string             `json:"aspectRatio"`
	TotalDurationMs int                `json:"totalDurationMs"`
	CoverImageUrl   string             `json:"coverImageUrl"`
	Shots           []*VideoShotOutput `json:"shots"`
}

type VideoShotOutput struct {
	ShotId           string `json:"shotId"`
	Name             string `json:"name"`
	FrameMs          int    `json:"frameMs"`
	DurationMs       int    `json:"durationMs"`
	CharacterNo      string `json:"characterNo"`
	SceneNo          string `json:"sceneNo"`
	Lens             string `json:"lens"`
	CameraMovement   string `json:"cameraMovement"`
	Prompt           string `json:"prompt"`
	Narration        string `json:"narration"`
	SnapshotStatus   string `json:"snapshotStatus"`
	SnapshotImageUrl string `json:"snapshotImageUrl"`
}

type VideoSnapshotCreateInput struct {
	UserId         string
	ProjectNo      string
	ShotId         string
	CharacterNo    string
	SceneNo        string
	Prompt         string
	Narration      string
	Lens           string
	CameraMovement string
}

type VideoSnapshotCreateOutput struct {
	ShotId           string `json:"shotId"`
	SnapshotStatus   string `json:"snapshotStatus"`
	SnapshotImageUrl string `json:"snapshotImageUrl"`
}

type VideoProjectListInput struct {
	UserId string
}

type VideoAssetSaveInput struct {
	ProjectNo   string
	AssetNo     string
	Type        string // character or scene
	Name        string
	Description string
	CoverImage  string
	Prompt      string
	Tags        []string
}

type VideoProjectCreateInput struct {
	UserId      string
	Name        string
	AspectRatio string
}
