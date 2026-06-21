package model

import (
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func ListChannelComplianceProfiles() ([]ChannelComplianceProfile, error) {
	var profiles []ChannelComplianceProfile
	err := DB.Order("channel_id asc").Find(&profiles).Error
	return profiles, err
}

func UpsertChannelComplianceProfile(profile *ChannelComplianceProfile) error {
	if profile == nil || profile.ChannelId <= 0 {
		return errors.New("invalid channel compliance profile")
	}
	profile.Provider = strings.TrimSpace(profile.Provider)
	profile.Region = strings.TrimSpace(profile.Region)
	return DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "channel_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"provider", "region", "cross_border", "notice_required", "updated_by", "updated_at",
		}),
	}).Create(profile).Error
}

func ListProviderComplianceProfiles() ([]ProviderComplianceProfile, error) {
	var profiles []ProviderComplianceProfile
	err := DB.Order("provider asc").Find(&profiles).Error
	return profiles, err
}

func UpsertProviderComplianceProfile(profile *ProviderComplianceProfile) error {
	if profile == nil || strings.TrimSpace(profile.Provider) == "" {
		return errors.New("provider is required")
	}
	profile.Provider = strings.TrimSpace(profile.Provider)
	profile.Region = strings.TrimSpace(profile.Region)
	return DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "provider"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"region", "cross_border", "notice_required", "updated_by", "updated_at",
		}),
	}).Create(profile).Error
}

func GetEffectiveChannelComplianceProfile(channelId int) (*ChannelComplianceProfile, error) {
	profile := &ChannelComplianceProfile{ChannelId: channelId}
	err := DB.Where("channel_id = ?", channelId).First(profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return profile, nil
	}
	if err != nil {
		return nil, err
	}
	profile.Configured = true
	if profile.Provider == "" {
		return profile, nil
	}

	var provider ProviderComplianceProfile
	err = DB.Where("provider = ?", profile.Provider).First(&provider).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return profile, nil
	}
	if err != nil {
		return nil, err
	}
	profile.CrossBorder = profile.CrossBorder || provider.CrossBorder
	profile.NoticeRequired = profile.NoticeRequired || provider.NoticeRequired
	if profile.Region == "" {
		profile.Region = provider.Region
	}
	return profile, nil
}
