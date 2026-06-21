package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/require"
)

func TestApplyInternalTestOverridesForcesSafetyAndCommercialSwitches(t *testing.T) {
	originalMode := common.InternalTestMode
	originalOptionMap := common.OptionMap
	originalRegister := common.RegisterEnabled
	originalPasswordRegister := common.PasswordRegisterEnabled
	originalInviter := common.QuotaForInviter
	originalInvitee := common.QuotaForInvitee
	originalSensitive := setting.CheckSensitiveEnabled
	originalPromptSensitive := setting.CheckSensitiveOnPromptEnabled
	originalStopSensitive := setting.StopOnSensitiveEnabled
	t.Cleanup(func() {
		common.InternalTestMode = originalMode
		common.OptionMap = originalOptionMap
		common.RegisterEnabled = originalRegister
		common.PasswordRegisterEnabled = originalPasswordRegister
		common.QuotaForInviter = originalInviter
		common.QuotaForInvitee = originalInvitee
		setting.CheckSensitiveEnabled = originalSensitive
		setting.CheckSensitiveOnPromptEnabled = originalPromptSensitive
		setting.StopOnSensitiveEnabled = originalStopSensitive
	})

	common.InternalTestMode = true
	common.OptionMap = map[string]string{}
	common.RegisterEnabled = true
	common.PasswordRegisterEnabled = true
	common.QuotaForInviter = 100
	common.QuotaForInvitee = 100
	setting.CheckSensitiveEnabled = false
	setting.CheckSensitiveOnPromptEnabled = false
	setting.StopOnSensitiveEnabled = false

	ApplyInternalTestOverrides()

	require.False(t, common.RegisterEnabled)
	require.False(t, common.PasswordRegisterEnabled)
	require.Zero(t, common.QuotaForInviter)
	require.Zero(t, common.QuotaForInvitee)
	require.True(t, setting.CheckSensitiveEnabled)
	require.True(t, setting.CheckSensitiveOnPromptEnabled)
	require.True(t, setting.StopOnSensitiveEnabled)
	require.Equal(t, "true", common.OptionMap["LogConsumeEnabled"])
}
