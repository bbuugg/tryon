package dto

// UserImageUploadInput 上传图片输入
type UserImageUploadInput struct {
	UserId      string
	ImageType   string
	Title       string
	Description string
	IsPublic    int
	PointsCost  int
}

// UserImageUploadOutput 上传图片输出
type UserImageUploadOutput struct {
	ImageNo    string
	ImageType  string
	Title      string
	FileName   string
	FileUrl    string
	IsPublic   int
	PointsCost int
}

// UserImageListInput 图片列表输入
type UserImageListInput struct {
	UserId    string // 为空则查公开
	ImageType string
	OnlyMine  bool
	Page      int
	PageSize  int
}

// UserImageListOutput 图片列表输出
type UserImageListOutput struct {
	List  []*UserImageItem
	Total int
	Page  int
}

// UserImageItem 图片列表项
type UserImageItem struct {
	ImageNo     string
	UserId      string
	ImageType   string
	Title       string
	Description string
	FileName    string
	FileUrl     string
	IsPublic    int
	UseCount    int
	PointsCost  int
	CreatedAt   string
}

// UserImageDeleteInput 删除图片输入
type UserImageDeleteInput struct {
	UserId  string
	ImageNo string
}

// UserImageDeleteOutput 删除图片输出
type UserImageDeleteOutput struct{}

// UserImageUpdateInput 更新图片输入
type UserImageUpdateInput struct {
	UserId      string
	ImageNo     string
	Title       string
	Description string
	IsPublic    *int
	PointsCost  *int
}

// UserImageUpdateOutput 更新图片输出
type UserImageUpdateOutput struct{}
