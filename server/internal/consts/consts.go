package consts

// Session keys
const (
	RedirectURIKey = "redirect_uri"
	UserIdKey      = "user_id"
)

// Auth context keys and root identity.
const (
	CtxUserUuidKey                 = "auth_user_uuid"
	CtxUserIsRootKey               = "auth_user_is_root"
	CtxUserIsDisabledKey           = "auth_user_is_disabled"
	CtxUserHasAcceptedAgreementKey = "auth_user_has_accepted_agreement"
	RootUserEmail                  = "chengyao0320@foxmail.com"
)

// Wallet change types and directions
const (
	WalletChangeTypeRegisterBonus = "register_bonus"
	WalletChangeTypeTaskDeduct    = "task_deduct"
	WalletChangeTypeTaskRefund    = "task_refund"

	WalletDirectionCredit = "credit"
	WalletDirectionDebit  = "debit"

	WalletBizTypeRegisterBonus = "register_bonus"
	WalletBizTypeTryOnTask     = "try_on_task"
)

// WalletTaskCostAmount is the number of points consumed per try-on task.
const WalletTaskCostAmount int64 = 100
