package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMigrateComplianceTablesIsIdempotent(t *testing.T) {
	require.NoError(t, migrateComplianceTables(DB))
	require.NoError(t, migrateComplianceTables(DB))

	tables := []interface{}{
		&LegalDocument{},
		&UserConsent{},
		&ChannelComplianceProfile{},
		&ProviderComplianceProfile{},
		&SensitiveWordRecord{},
		&ComplianceLog{},
		&Complaint{},
		&DataRequest{},
		&AdminAuditLog{},
		&BlockedIP{},
		&TokenSecret{},
		&ChannelSecret{},
		&PaymentComplianceEvent{},
	}
	for _, table := range tables {
		require.True(t, DB.Migrator().HasTable(table))
	}
}

func TestUserConsentVersionIsUniquePerUserAndType(t *testing.T) {
	require.NoError(t, migrateComplianceTables(DB))
	t.Cleanup(func() {
		DB.Where("user_id = ?", 987654).Delete(&UserConsent{})
	})

	consent := UserConsent{
		UserId:       987654,
		ConsentType:  "privacy_policy",
		Version:      "2026-06-19",
		AcceptedAt:   1,
		Ip:           "127.0.0.1",
		UserAgent:    "compliance-migration-test",
		EvidenceHash: "evidence",
	}
	require.NoError(t, DB.Create(&consent).Error)

	duplicate := consent
	duplicate.Id = 0
	require.Error(t, DB.Create(&duplicate).Error)
}

func TestLegalDocumentPublishingArchivesPreviousVersion(t *testing.T) {
	require.NoError(t, migrateComplianceTables(DB))
	documentType := "test_legal_document"
	t.Cleanup(func() {
		DB.Where("document_type = ?", documentType).Delete(&LegalDocument{})
	})

	first := LegalDocument{
		DocumentType: documentType,
		Version:      "v1",
		Title:        "Version one",
		Content:      "First content",
		ContentHash:  "first",
	}
	require.NoError(t, CreateLegalDocument(&first))
	require.NoError(t, PublishLegalDocument(first.Id))

	first.Title = "Changed after publish"
	require.ErrorIs(t, UpdateDraftLegalDocument(&first), ErrPublishedLegalDocumentImmutable)

	second := LegalDocument{
		DocumentType: documentType,
		Version:      "v2",
		Title:        "Version two",
		Content:      "Second content",
		ContentHash:  "second",
	}
	require.NoError(t, CreateLegalDocument(&second))
	require.NoError(t, PublishLegalDocument(second.Id))

	firstStored, err := GetLegalDocumentById(first.Id)
	require.NoError(t, err)
	require.Equal(t, LegalDocumentStatusArchived, firstStored.Status)

	secondStored, err := GetLegalDocumentById(second.Id)
	require.NoError(t, err)
	require.Equal(t, LegalDocumentStatusPublished, secondStored.Status)
	require.NotZero(t, secondStored.PublishedAt)
}
