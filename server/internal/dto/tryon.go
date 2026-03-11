package dto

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

type TryOnProviderManageListInput struct{}

type TryOnProviderManageListOutput struct {
	List []*TryOnProviderManageItemOutput
}

type TryOnProviderManageItemOutput struct {
	Id           int64
	ProviderKey  string
	AdapterKey   string
	ProviderName string
	Description  string
	Status       int
	Sort         int
	ConfigJson   string
	HasAdapter   bool
}

type TryOnProviderSaveInput struct {
	Id           int64
	ProviderKey  string
	AdapterKey   string
	ProviderName string
	Description  string
	Status       int
	Sort         int
	ConfigJson   string
}

type TryOnProviderSaveOutput struct {
	Id int64
}

type TryOnProviderDeleteInput struct {
	Id int64
}

type TryOnProviderDeleteOutput struct {
	Id int64
}

type TryOnProviderOptionOutput struct {
	ProviderKey string
	Label       string
	Description string
	Models      []*TryOnModelOptionOutput
}

type TryOnModelManageListInput struct {
	ProviderId int64
}

type TryOnModelManageListOutput struct {
	List []*TryOnModelManageItemOutput
}

type TryOnModelManageItemOutput struct {
	Id           int64
	ProviderId   int64
	ProviderKey  string
	ProviderName string
	ModelKey     string
	ModelName    string
	Description  string
	Capability   string
	Status       int
	IsDefault    int
	Sort         int
	ConfigJson   string
}

type TryOnModelSaveInput struct {
	Id          int64
	ProviderId  int64
	ModelKey    string
	ModelName   string
	Description string
	Capability  string
	Status      int
	IsDefault   int
	Sort        int
	ConfigJson  string
}

type TryOnModelSaveOutput struct {
	Id int64
}

type TryOnModelDeleteInput struct {
	Id int64
}

type TryOnModelDeleteOutput struct {
	Id int64
}

type TryOnUserManageListInput struct {
	Search   string
	Page     int
	PageSize int
}

type TryOnUserManageListOutput struct {
	List     []*TryOnUserManageItemOutput
	Total    int
	Page     int
	PageSize int
}

type TryOnUserManageItemOutput struct {
	Uuid       string
	Name       string
	Email      string
	Avatar     string
	IsDisabled bool
	Points     int64
	TaskCount  int
	CreatedAt  string
	UpdatedAt  string
}

type TryOnUpdateUserDisabledInput struct {
	UserUuid   string
	IsDisabled int
}

type TryOnUpdateUserDisabledOutput struct {
	UserUuid   string
	IsDisabled bool
}

type TryOnUpdateUserPointsInput struct {
	UserUuid string
	Points   int64
}

type TryOnUpdateUserPointsOutput struct {
	UserUuid string
	Points   int64
}

type TryOnWalletLedgerListInput struct {
	UserUuid string
	Page     int
	PageSize int
}

type TryOnWalletLedgerListOutput struct {
	List     []*TryOnWalletLedgerItemOutput
	Total    int
	Page     int
	PageSize int
}

type TryOnWalletLedgerItemOutput struct {
	OrderNo       string
	ChangeType    string
	Direction     string
	Amount        int64
	BalanceBefore int64
	BalanceAfter  int64
	BizType       string
	BizId         string
	CreatedAt     string
}

type TryOnTaskManageListInput struct {
	Status   string
	Search   string
	Page     int
	PageSize int
}

type TryOnTaskManageListOutput struct {
	List     []*TryOnTaskManageItemOutput
	Total    int
	Page     int
	PageSize int
}

type TryOnTaskManageUserOutput struct {
	Uuid       string
	Name       string
	Email      string
	Avatar     string
	IsDisabled bool
}

type TryOnTaskManageItemOutput struct {
	TaskNo           string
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
	User             *TryOnTaskManageUserOutput
}

type TryOnTaskManageDeleteInput struct {
	TaskNo string
}

type TryOnTaskManageDeleteOutput struct {
	TaskNo string
}

type TryOnTaskDeleteInput struct {
	TaskNo   string
	UserUuid string
}

type TryOnTaskDeleteOutput struct {
	TaskNo string
}

type TryOnModelOptionOutput struct {
	ModelKey    string
	Label       string
	Description string
}

type TryOnTaskCreateInput struct {
	UserUuid         string // passport UUID，从 session 取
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
	TaskNo string
	Status string
}

type TryOnTaskListInput struct {
	UserUuid string
	Status   string
	Page     int
	PageSize int
}

type TryOnPublicTaskListInput struct {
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
	TaskNo           string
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
	IsPublic         bool
	FinishedAt       string
	CreatedAt        string
	UpdatedAt        string
}

type TryOnTaskDetailInput struct {
	TaskNo   string
	UserUuid string
}

type TryOnPublicTaskDetailInput struct {
	TaskNo string
}

type TryOnTaskDetailOutput struct {
	TaskNo           string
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
	IsPublic         bool
	FinishedAt       string
	CreatedAt        string
	UpdatedAt        string
	QueuePosition    int
	AheadCount       int
	Assets           []*TryOnTaskAssetOutput
}

type TryOnUpdateTaskPublicInput struct {
	TaskNo   string
	UserUuid string
	IsPublic bool
}

type TryOnUpdateTaskPublicOutput struct {
	TaskNo   string
	IsPublic bool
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
