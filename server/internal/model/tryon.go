package model

type TryOnUploadFileInput struct {
	AssetType string
}

type TryOnUploadFileOutput struct {
	AssetType string
	FileName  string
	FileUrl   string
}

type TryOnGenerateMessage struct {
	TaskId int64 `json:"taskId"`
}

type TryOnProviderCatalogOutput struct {
	List []*TryOnProviderOptionOutput
}

type TryOnProviderOptionOutput struct {
	ProviderKey string
	Label       string
	Description string
	Models      []*TryOnModelOptionOutput
}

type TryOnModelOptionOutput struct {
	ModelKey    string
	Label       string
	Description string
}

type TryOnTaskCreateInput struct {
	UserId           int64
	Prompt           string
	ProviderKey      string
	ModelKey         string
	GarmentType      string
	FitPriority      string
	Strength         int
	ModelImageName   string
	ModelImageUrl    string
	GarmentImageName string
	GarmentImageUrl  string
}

type TryOnTaskCreateOutput struct {
	TaskId int64
	TaskNo string
	Status string
}

type TryOnTaskListInput struct {
	UserId   int64
	Status   string
	Page     int
	PageSize int
}

type TryOnTaskListOutput struct {
	List     []*TryOnTaskListItemOutput
	Total    int
	Page     int
	PageSize int
}

type TryOnTaskListItemOutput struct {
	TaskId           int64
	TaskNo           string
	UserId           int64
	Status           string
	Prompt           string
	ProviderKey      string
	ModelKey         string
	GarmentType      string
	FitPriority      string
	Strength         int
	ModelImageName   string
	ModelImageUrl    string
	GarmentImageName string
	GarmentImageUrl  string
	ResultImageName  string
	ResultImageUrl   string
	ResultSummary    string
	FailReason       string
	FinishedAt       string
	CreatedAt        string
	UpdatedAt        string
}

type TryOnTaskDetailInput struct {
	TaskId int64
}

type TryOnTaskDetailOutput struct {
	TaskId           int64
	TaskNo           string
	UserId           int64
	Status           string
	Prompt           string
	ProviderKey      string
	ModelKey         string
	GarmentType      string
	FitPriority      string
	Strength         int
	ModelImageName   string
	ModelImageUrl    string
	GarmentImageName string
	GarmentImageUrl  string
	ResultImageName  string
	ResultImageUrl   string
	ResultSummary    string
	FailReason       string
	FinishedAt       string
	CreatedAt        string
	UpdatedAt        string
	Assets           []*TryOnTaskAssetOutput
}

type TryOnTaskAssetOutput struct {
	AssetType string
	FileName  string
	FileUrl   string
}

type TryOnTaskCallbackInput struct {
	TaskId          int64
	Status          string
	ResultImageName string
	ResultImageUrl  string
	ResultSummary   string
	FailReason      string
}

type TryOnTaskCallbackOutput struct {
	TaskId int64
	Status string
}
