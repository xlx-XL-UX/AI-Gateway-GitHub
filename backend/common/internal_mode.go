package common

const InternalTestNotice = "内部测试版，仅限受邀用户使用"

var InternalTestMode bool
var InternalTestAllowCrossBorder bool
var InternalTestBootstrapLegal bool

func ApplyInternalTestMode() {
	if !InternalTestMode {
		return
	}
	RegisterEnabled = false
	PasswordRegisterEnabled = false
	QuotaForInviter = 0
	QuotaForInvitee = 0
	TopUpLink = ""
	LogConsumeEnabled = true

	OptionMapRWMutex.Lock()
	defer OptionMapRWMutex.Unlock()
	if OptionMap == nil {
		return
	}
	OptionMap["RegisterEnabled"] = "false"
	OptionMap["PasswordRegisterEnabled"] = "false"
	OptionMap["QuotaForInviter"] = "0"
	OptionMap["QuotaForInvitee"] = "0"
	OptionMap["TopUpLink"] = ""
	OptionMap["LogConsumeEnabled"] = "true"
}
