package types

// State of Auto Reload on the account.
// - `disabled`: off or never set up.
// - `active`: on, with no refill processing or blocked.
// - `auto_reload_pending`: a refill is processing. Check again shortly.
// - `payment_failed`: the last refill failed and Auto Reload is paused. In [Developer Billing](https://magichour.ai/developer?tab=analytics-billing), update the payment method in Auto Reload and turn it back on.
// - `spending_limit_reached`: the monthly limit blocked the last refill.
//
// After an `insufficient_credits` rejection, resubmit the same request, including any `model` and `resolution` from the rejection, once `credits` covers its `credits_required`. If the rejection omits that field, estimate the same request first.
type V1AccountListResponseAutoReloadStatusEnum string

const (
	V1AccountListResponseAutoReloadStatusEnumActive               V1AccountListResponseAutoReloadStatusEnum = "active"
	V1AccountListResponseAutoReloadStatusEnumAutoReloadPending    V1AccountListResponseAutoReloadStatusEnum = "auto_reload_pending"
	V1AccountListResponseAutoReloadStatusEnumDisabled             V1AccountListResponseAutoReloadStatusEnum = "disabled"
	V1AccountListResponseAutoReloadStatusEnumPaymentFailed        V1AccountListResponseAutoReloadStatusEnum = "payment_failed"
	V1AccountListResponseAutoReloadStatusEnumSpendingLimitReached V1AccountListResponseAutoReloadStatusEnum = "spending_limit_reached"
)
