package middleware

import (
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

const (
	InternalTestCodeRegistrationDisabled = "INTERNAL_TEST_REGISTRATION_DISABLED"
	InternalTestCodePaymentDisabled      = "INTERNAL_TEST_PAYMENT_DISABLED"
	InternalTestCodeInvitationDisabled   = "INTERNAL_TEST_INVITATION_DISABLED"
	InternalTestCodeCrossBorderDisabled  = "INTERNAL_TEST_CROSS_BORDER_DISABLED"
	InternalTestCodeChannelNotClassified = "INTERNAL_TEST_CHANNEL_NOT_CLASSIFIED"
)

var internalTestPaymentPaths = map[string]struct{}{
	"/api/user/topup":                     {},
	"/api/user/pay":                       {},
	"/api/user/amount":                    {},
	"/api/user/stripe/pay":                {},
	"/api/user/stripe/amount":             {},
	"/api/user/creem/pay":                 {},
	"/api/user/waffo/pay":                 {},
	"/api/user/waffo/amount":              {},
	"/api/user/waffo-pancake/pay":         {},
	"/api/user/waffo-pancake/amount":      {},
	"/api/subscription/balance/pay":       {},
	"/api/subscription/epay/pay":          {},
	"/api/subscription/stripe/pay":        {},
	"/api/subscription/creem/pay":         {},
	"/api/subscription/waffo-pancake/pay": {},
}

func abortInternalTest(c *gin.Context, code, message string) {
	c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
		"success": false,
		"code":    code,
		"message": message,
	})
}

// InternalTestAPIGuard enforces deployment policy server-side. UI hiding is
// only a convenience; direct requests remain blocked.
func InternalTestAPIGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.InternalTestMode {
			c.Next()
			return
		}

		path := c.Request.URL.Path
		method := c.Request.Method
		if method == http.MethodPost && path == "/api/user/register" {
			abortInternalTest(c, InternalTestCodeRegistrationDisabled, common.InternalTestNotice)
			return
		}
		if _, blocked := internalTestPaymentPaths[path]; blocked && method == http.MethodPost {
			abortInternalTest(c, InternalTestCodePaymentDisabled, "内部测试期间暂不开放支付")
			return
		}
		if strings.HasPrefix(path, "/api/stripe/webhook") ||
			strings.HasPrefix(path, "/api/creem/webhook") ||
			strings.HasPrefix(path, "/api/waffo/webhook") ||
			strings.HasPrefix(path, "/api/waffo-pancake/webhook") ||
			path == "/api/user/epay/notify" {
			abortInternalTest(c, InternalTestCodePaymentDisabled, "内部测试期间暂不接收支付回调")
			return
		}
		if path == "/api/user/aff" || path == "/api/user/aff_transfer" {
			abortInternalTest(c, InternalTestCodeInvitationDisabled, "内部测试期间暂不开放邀请返佣")
			return
		}
		c.Next()
	}
}
