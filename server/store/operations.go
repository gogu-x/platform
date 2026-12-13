package store

// Operation values are persisted and shared with the admin API.
type Operation string

const (
	OpWhitelistAdd      Operation = "whitelist_add"
	OpWhitelistRemove   Operation = "whitelist_remove"
	OpLoginBlock        Operation = "login_block"
	OpLoginUnblock      Operation = "login_unblock"
	OpForceOffline      Operation = "force_offline"
	OpAuthUpdate        Operation = "auth_update"
	OpSecretRotate      Operation = "secret_rotate"
	OpServerUpdate      Operation = "server_update"
	OpServerCreate      Operation = "server_create"
	OpChannelUpdate     Operation = "channel_update"
	OpChannelCreate     Operation = "channel_create"
	OpLoginMethodUpdate Operation = "login_method_update"
	OpRuleUpdate        Operation = "rule_update"
	OpAccountCreate     Operation = "account_create"
)
const (
	ResultProjectDisabled    = "project_disabled"
	ResultServerMaintenance  = "server_maintenance"
	ResultAccountBlocked     = "account_blocked"
	ResultMethodDisabled     = "method_disabled"
	ResultLoginPaused        = "login_paused"
	ResultWhitelistRequired  = "whitelist_required"
	ResultLoginSuccess       = "login_success"
	ResultChannelUnavailable = "channel_unavailable"
	ResultInvalidCredential  = "invalid_credential"
	ResultAccountMissing     = "account_missing"
	ResultWrongPassword      = "wrong_password"
	ResultServerRequired     = "server_required"
)
const (
	LoginPassword = 0
	LoginGuest    = 1
	LoginWeChat   = 2
)
const (
	RuleOpen      = 0
	RuleWhitelist = 1
	RulePaused    = 2
)

func (op Operation) IsBulkAction() bool {
	switch op {
	case OpWhitelistAdd, OpWhitelistRemove, OpLoginBlock, OpLoginUnblock, OpForceOffline:
		return true
	}
	return false
}
