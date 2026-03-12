package consts

// Session keys
const (
	RedirectURIKey       = "redirect_uri"
	UserIdKey            = "user_id"
	InviteCodeQueryKey   = "invite_code"
	InviteCodeSessionKey = "invite_code"
)

// Auth context keys and root identity.
const (
	CtxUserUuidKey       = "auth_user_uuid"
	CtxUserIsRootKey     = "auth_user_is_root"
	CtxUserIsDisabledKey = "auth_user_is_disabled"
	RootUserEmail        = "chengyao0320@foxmail.com"
)

// Wallet change types and directions
const (
	WalletChangeTypeRegisterBonus  = "register_bonus"
	WalletChangeTypeInviteReward   = "invite_reward"
	WalletChangeTypeTaskDeduct     = "task_deduct"
	WalletChangeTypeTaskRefund     = "task_refund"
	WalletChangeTypeAdminAdjust    = "admin_adjust"
	WalletChangeTypeImageDeduct    = "image_deduct"  // 使用他人图片扣除
	WalletChangeTypeImageEarning   = "image_earning" // 图片被使用收益

	WalletDirectionCredit = "credit"
	WalletDirectionDebit  = "debit"

	WalletBizTypeRegisterBonus = "register_bonus"
	WalletBizTypeInviteReward  = "invite_reward"
	WalletBizTypeTryOnTask     = "try_on_task"
	WalletBizTypeAdminAdjust   = "admin_adjust"
	WalletBizTypeUserImage     = "user_image" // 用户图片使用费
)

// WalletTaskCostAmount is the number of points consumed per try-on task.
const WalletTaskCostAmount int64 = 100

// Invite and register bonus amounts.
const (
	RegisterBonusAmount        int64 = 500
	InvitedRegisterBonusAmount int64 = 1000
	InviteRewardAmount         int64 = 500
)
