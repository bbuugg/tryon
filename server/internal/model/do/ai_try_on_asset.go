package do

import "github.com/gogf/gf/v2/frame/g"

type AiTryOnAsset struct {
	g.Meta    `orm:"table:ai_try_on_asset, do:true"`
	Id        interface{}
	TaskId    interface{}
	AssetType interface{}
	FileName  interface{}
	FileUrl   interface{}
	Sort      interface{}
	CreatedAt interface{}
	UpdatedAt interface{}
	DeletedAt interface{}
}
