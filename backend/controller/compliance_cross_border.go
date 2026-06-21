package controller

import (
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

type channelComplianceProfileRequest struct {
	Provider                  string `json:"provider"`
	Region                    string `json:"region"`
	CrossBorder               bool   `json:"cross_border"`
	CrossBorderNoticeRequired bool   `json:"cross_border_notice_required"`
}

type providerComplianceProfileRequest struct {
	Provider                  string `json:"provider"`
	Region                    string `json:"region"`
	CrossBorder               bool   `json:"cross_border"`
	CrossBorderNoticeRequired bool   `json:"cross_border_notice_required"`
}

func AdminListChannelComplianceProfiles(c *gin.Context) {
	profiles, err := model.ListChannelComplianceProfiles()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, profiles)
}

func AdminUpsertChannelComplianceProfile(c *gin.Context) {
	channelId, err := parsePositiveId(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid channel id"})
		return
	}
	if _, err := model.GetChannelById(channelId, false); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "channel not found"})
		return
	}
	var req channelComplianceProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid request"})
		return
	}
	profile := model.ChannelComplianceProfile{
		ChannelId:      channelId,
		Provider:       strings.TrimSpace(req.Provider),
		Region:         strings.TrimSpace(req.Region),
		CrossBorder:    req.CrossBorder,
		NoticeRequired: req.CrossBorderNoticeRequired,
		UpdatedBy:      c.GetInt("id"),
	}
	if err := model.UpsertChannelComplianceProfile(&profile); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, profile)
}

func AdminListProviderComplianceProfiles(c *gin.Context) {
	profiles, err := model.ListProviderComplianceProfiles()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, profiles)
}

func AdminUpsertProviderComplianceProfile(c *gin.Context) {
	var req providerComplianceProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Provider) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "provider is required"})
		return
	}
	profile := model.ProviderComplianceProfile{
		Provider:       strings.TrimSpace(req.Provider),
		Region:         strings.TrimSpace(req.Region),
		CrossBorder:    req.CrossBorder,
		NoticeRequired: req.CrossBorderNoticeRequired,
		UpdatedBy:      c.GetInt("id"),
	}
	if err := model.UpsertProviderComplianceProfile(&profile); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, profile)
}
