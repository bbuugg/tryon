package consts

// Session keys
const (
	RedirectURIKey = "redirect_uri"
	UserIdKey      = "user_id"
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
