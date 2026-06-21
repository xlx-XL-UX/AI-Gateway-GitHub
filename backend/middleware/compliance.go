package middleware

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

const (
	ComplianceCodeNeedLegalDocuments    = "NEED_ACCEPT_LEGAL_DOCUMENTS"
	ComplianceCodeNeedCrossBorderNotice = "NEED_ACCEPT_CROSS_BORDER_NOTICE"
)

var requiredLegalConsentTypes = []string{
	"user_agreement",
	"privacy_policy",
	"ai_disclaimer",
}

func abortCompliance(c *gin.Context, code string, message string, data gin.H) {
	c.JSON(http.StatusForbidden, gin.H{
		"success": false,
		"code":    code,
		"message": message,
		"data":    data,
		"error": gin.H{
			"type":    "compliance_error",
			"code":    code,
			"message": message,
		},
	})
	c.Abort()
}

func RequireLegalConsent() gin.HandlerFunc {
	return func(c *gin.Context) {
		missing, err := model.GetMissingCurrentConsents(c.GetInt("id"), requiredLegalConsentTypes)
		if err != nil {
			common.ApiError(c, err)
			c.Abort()
			return
		}
		if len(missing) == 0 {
			c.Next()
			return
		}
		items := make([]gin.H, 0, len(missing))
		for _, document := range missing {
			items = append(items, gin.H{
				"consent_type": document.DocumentType,
				"version":      document.Version,
				"title":        document.Title,
			})
		}
		abortCompliance(c, ComplianceCodeNeedLegalDocuments, "latest legal documents must be accepted", gin.H{"missing": items})
	}
}

func RequireCrossBorderConsent() gin.HandlerFunc {
	return func(c *gin.Context) {
		channelId := common.GetContextKeyInt(c, constant.ContextKeyChannelId)
		if channelId <= 0 {
			c.Next()
			return
		}
		profile, err := model.GetEffectiveChannelComplianceProfile(channelId)
		if err != nil {
			common.ApiError(c, err)
			c.Abort()
			return
		}
		if common.InternalTestMode && !profile.Configured {
			abortCompliance(c, InternalTestCodeChannelNotClassified, "channel compliance profile is required during internal testing", gin.H{
				"channel_id": channelId,
			})
			return
		}
		if !profile.CrossBorder || !profile.NoticeRequired {
			c.Next()
			return
		}
		if common.InternalTestMode && !common.InternalTestAllowCrossBorder {
			abortCompliance(c, InternalTestCodeCrossBorderDisabled, "cross-border channels are disabled during internal testing", gin.H{
				"channel_id": channelId,
				"provider":   profile.Provider,
				"region":     profile.Region,
			})
			return
		}
		published, accepted, err := model.HasAcceptedCurrentConsent(c.GetInt("id"), "cross_border_notice")
		if err != nil {
			common.ApiError(c, err)
			c.Abort()
			return
		}
		if published && accepted {
			c.Next()
			return
		}
		abortCompliance(c, ComplianceCodeNeedCrossBorderNotice, "cross-border data transfer notice must be accepted", gin.H{
			"channel_id": channelId,
			"provider":   profile.Provider,
			"region":     profile.Region,
		})
	}
}
