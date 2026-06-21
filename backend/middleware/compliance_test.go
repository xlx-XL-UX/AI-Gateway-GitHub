package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupComplianceMiddlewareDB(t *testing.T) {
	t.Helper()
	originalDB := model.DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&model.LegalDocument{},
		&model.UserConsent{},
		&model.ChannelComplianceProfile{},
		&model.ProviderComplianceProfile{},
	))
	model.DB = db
	t.Cleanup(func() { model.DB = originalDB })
}

func publishMiddlewareTestDocument(t *testing.T, documentType string) model.LegalDocument {
	t.Helper()
	document := model.LegalDocument{
		DocumentType: documentType,
		Version:      "v1",
		Title:        documentType,
		Content:      documentType + " content",
		ContentHash:  documentType + "-hash",
	}
	require.NoError(t, model.CreateLegalDocument(&document))
	require.NoError(t, model.PublishLegalDocument(document.Id))
	return document
}

func performComplianceMiddlewareRequest(middlewares ...gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handlers := []gin.HandlerFunc{
		func(c *gin.Context) {
			c.Set("id", 1001)
			common.SetContextKey(c, constant.ContextKeyChannelId, 2001)
			c.Next()
		},
	}
	handlers = append(handlers, middlewares...)
	handlers = append(handlers, func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"success": true})
	})
	router.POST("/v1/chat/completions", handlers...)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	router.ServeHTTP(recorder, request)
	return recorder
}

func responseComplianceCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	code, _ := body["code"].(string)
	return code
}

func TestChatRequiresLatestLegalDocumentsThenAllowsAcceptedUser(t *testing.T) {
	setupComplianceMiddlewareDB(t)
	documents := []model.LegalDocument{
		publishMiddlewareTestDocument(t, "user_agreement"),
		publishMiddlewareTestDocument(t, "privacy_policy"),
		publishMiddlewareTestDocument(t, "ai_disclaimer"),
	}

	blocked := performComplianceMiddlewareRequest(RequireLegalConsent())
	require.Equal(t, http.StatusForbidden, blocked.Code)
	require.Equal(t, ComplianceCodeNeedLegalDocuments, responseComplianceCode(t, blocked))

	consents := make([]model.UserConsent, 0, len(documents))
	for _, document := range documents {
		consents = append(consents, model.UserConsent{
			UserId:      1001,
			ConsentType: document.DocumentType,
			Version:     document.Version,
			AcceptedAt:  1,
		})
	}
	require.NoError(t, model.RecordUserConsents(consents))

	allowed := performComplianceMiddlewareRequest(RequireLegalConsent())
	require.Equal(t, http.StatusOK, allowed.Code)
}

func TestCrossBorderChannelRequiresNoticeThenAllowsAcceptedUser(t *testing.T) {
	setupComplianceMiddlewareDB(t)
	document := publishMiddlewareTestDocument(t, "cross_border_notice")
	require.NoError(t, model.UpsertChannelComplianceProfile(&model.ChannelComplianceProfile{
		ChannelId:      2001,
		Provider:       "overseas-provider",
		Region:         "US",
		CrossBorder:    true,
		NoticeRequired: true,
	}))

	blocked := performComplianceMiddlewareRequest(RequireCrossBorderConsent())
	require.Equal(t, http.StatusForbidden, blocked.Code)
	require.Equal(t, ComplianceCodeNeedCrossBorderNotice, responseComplianceCode(t, blocked))

	require.NoError(t, model.RecordUserConsents([]model.UserConsent{{
		UserId:      1001,
		ConsentType: "cross_border_notice",
		Version:     document.Version,
		AcceptedAt:  1,
	}}))

	allowed := performComplianceMiddlewareRequest(RequireCrossBorderConsent())
	require.Equal(t, http.StatusOK, allowed.Code)
}

func TestInternalTestModeBlocksCrossBorderEvenAfterConsent(t *testing.T) {
	setupComplianceMiddlewareDB(t)
	document := publishMiddlewareTestDocument(t, "cross_border_notice")
	require.NoError(t, model.UpsertChannelComplianceProfile(&model.ChannelComplianceProfile{
		ChannelId: 2001, Provider: "overseas-provider", Region: "US", CrossBorder: true, NoticeRequired: true,
	}))
	require.NoError(t, model.RecordUserConsents([]model.UserConsent{{
		UserId: 1001, ConsentType: "cross_border_notice", Version: document.Version, AcceptedAt: 1,
	}}))
	originalMode := common.InternalTestMode
	originalAllow := common.InternalTestAllowCrossBorder
	common.InternalTestMode = true
	common.InternalTestAllowCrossBorder = false
	t.Cleanup(func() {
		common.InternalTestMode = originalMode
		common.InternalTestAllowCrossBorder = originalAllow
	})

	blocked := performComplianceMiddlewareRequest(RequireCrossBorderConsent())
	require.Equal(t, http.StatusForbidden, blocked.Code)
	require.Equal(t, InternalTestCodeCrossBorderDisabled, responseComplianceCode(t, blocked))
}

func TestInternalTestModeBlocksUnclassifiedChannel(t *testing.T) {
	setupComplianceMiddlewareDB(t)
	originalMode := common.InternalTestMode
	common.InternalTestMode = true
	t.Cleanup(func() { common.InternalTestMode = originalMode })

	blocked := performComplianceMiddlewareRequest(RequireCrossBorderConsent())
	require.Equal(t, http.StatusForbidden, blocked.Code)
	require.Equal(t, InternalTestCodeChannelNotClassified, responseComplianceCode(t, blocked))
}
