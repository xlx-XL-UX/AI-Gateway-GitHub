package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func performInternalTestRequest(method, path string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(InternalTestAPIGuard())
	router.Any("/*path", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(method, path, nil))
	return recorder
}

func TestInternalTestAPIGuardBlocksCommercialEntryPoints(t *testing.T) {
	original := common.InternalTestMode
	common.InternalTestMode = true
	t.Cleanup(func() { common.InternalTestMode = original })

	tests := []struct {
		method string
		path   string
		code   string
	}{
		{http.MethodPost, "/api/user/register", InternalTestCodeRegistrationDisabled},
		{http.MethodPost, "/api/user/stripe/pay", InternalTestCodePaymentDisabled},
		{http.MethodPost, "/api/stripe/webhook", InternalTestCodePaymentDisabled},
		{http.MethodGet, "/api/user/aff", InternalTestCodeInvitationDisabled},
	}
	for _, test := range tests {
		recorder := performInternalTestRequest(test.method, test.path)
		require.Equal(t, http.StatusForbidden, recorder.Code)
		require.Contains(t, recorder.Body.String(), test.code)
	}

	require.Equal(t, http.StatusNoContent, performInternalTestRequest(http.MethodPost, "/api/user/login").Code)
}
