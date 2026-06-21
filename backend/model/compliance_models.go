package model

import (
	"fmt"

	"gorm.io/gorm"
)

const (
	ComplianceStatusDisabled = 0
	ComplianceStatusEnabled  = 1

	LegalDocumentStatusDraft     = 0
	LegalDocumentStatusPublished = 1
	LegalDocumentStatusArchived  = 2
)

// LegalDocument stores immutable, versioned legal text. Publishing a new
// version does not overwrite evidence associated with an older version.
type LegalDocument struct {
	Id           int    `json:"id"`
	DocumentType string `json:"document_type" gorm:"type:varchar(32);not null;uniqueIndex:idx_legal_document_version,priority:1"`
	Version      string `json:"version" gorm:"type:varchar(64);not null;uniqueIndex:idx_legal_document_version,priority:2"`
	Title        string `json:"title" gorm:"type:varchar(255);not null"`
	Content      string `json:"content" gorm:"type:text;not null"`
	ContentHash  string `json:"content_hash" gorm:"type:char(64);not null"`
	Status       int    `json:"status" gorm:"type:int;not null;default:0;index"`
	PublishedAt  int64  `json:"published_at" gorm:"type:bigint;default:0;index"`
	CreatedBy    int    `json:"created_by" gorm:"index"`
	CreatedAt    int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (LegalDocument) TableName() string { return "legal_documents" }

// UserConsent is append-only evidence that a user accepted one exact version.
type UserConsent struct {
	Id           int    `json:"id"`
	UserId       int    `json:"user_id" gorm:"not null;index;uniqueIndex:idx_user_consent_version,priority:1"`
	ConsentType  string `json:"consent_type" gorm:"type:varchar(32);not null;index;uniqueIndex:idx_user_consent_version,priority:2"`
	Version      string `json:"version" gorm:"type:varchar(64);not null;uniqueIndex:idx_user_consent_version,priority:3"`
	AcceptedAt   int64  `json:"accepted_at" gorm:"type:bigint;not null;index"`
	Ip           string `json:"ip" gorm:"type:varchar(64);default:''"`
	UserAgent    string `json:"user_agent" gorm:"type:varchar(512);default:''"`
	EvidenceHash string `json:"evidence_hash" gorm:"type:char(64);default:''"`
	CreatedAt    int64  `json:"created_at" gorm:"autoCreateTime"`
}

func (UserConsent) TableName() string { return "user_consents" }

// ChannelComplianceProfile keeps compliance metadata outside the upstream
// Channel model so New API upgrades do not need to merge schema fields.
type ChannelComplianceProfile struct {
	ChannelId      int    `json:"channel_id" gorm:"primaryKey;autoIncrement:false"`
	Provider       string `json:"provider" gorm:"type:varchar(64);default:'';index"`
	Region         string `json:"region" gorm:"type:varchar(32);default:'';index"`
	CrossBorder    bool   `json:"cross_border" gorm:"not null;default:false;index"`
	NoticeRequired bool   `json:"cross_border_notice_required" gorm:"not null;default:false"`
	UpdatedBy      int    `json:"updated_by" gorm:"index"`
	CreatedAt      int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      int64  `json:"updated_at" gorm:"autoUpdateTime"`
	Configured     bool   `json:"configured" gorm:"-"`
}

func (ChannelComplianceProfile) TableName() string { return "channel_compliance_profiles" }

type ProviderComplianceProfile struct {
	Provider       string `json:"provider" gorm:"type:varchar(64);primaryKey"`
	Region         string `json:"region" gorm:"type:varchar(32);default:'';index"`
	CrossBorder    bool   `json:"cross_border" gorm:"not null;default:false;index"`
	NoticeRequired bool   `json:"cross_border_notice_required" gorm:"not null;default:false"`
	UpdatedBy      int    `json:"updated_by" gorm:"index"`
	CreatedAt      int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (ProviderComplianceProfile) TableName() string { return "provider_compliance_profiles" }

type SensitiveWordRecord struct {
	Id        int    `json:"id"`
	Word      string `json:"word" gorm:"type:varchar(255);not null;uniqueIndex:idx_sensitive_word_category,priority:1"`
	Category  string `json:"category" gorm:"type:varchar(64);not null;default:'general';index;uniqueIndex:idx_sensitive_word_category,priority:2"`
	RiskLevel string `json:"risk_level" gorm:"type:varchar(16);not null;default:'high';index"`
	Status    int    `json:"status" gorm:"type:int;not null;default:1;index"`
	CreatedBy int    `json:"created_by" gorm:"index"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (SensitiveWordRecord) TableName() string { return "sensitive_words" }

type ComplianceLog struct {
	Id           int64  `json:"id"`
	UserId       int    `json:"user_id" gorm:"index"`
	TokenId      int    `json:"api_key_id" gorm:"index"`
	ChannelId    int    `json:"channel_id" gorm:"index"`
	RequestId    string `json:"request_id" gorm:"type:varchar(64);not null;index"`
	Model        string `json:"model" gorm:"type:varchar(128);default:'';index"`
	Provider     string `json:"provider" gorm:"type:varchar(64);default:'';index"`
	RiskType     string `json:"risk_type" gorm:"type:varchar(64);not null;index"`
	RiskLevel    string `json:"risk_level" gorm:"type:varchar(16);not null;index"`
	MatchedWords string `json:"matched_words" gorm:"type:text"`
	Action       string `json:"action" gorm:"type:varchar(32);not null;index"`
	ReviewStatus string `json:"review_status" gorm:"type:varchar(32);not null;default:'none';index"`
	ReviewerId   int    `json:"reviewer_id" gorm:"index"`
	ReviewResult string `json:"review_result" gorm:"type:text"`
	ContentHash  string `json:"content_hash" gorm:"type:char(64);default:'';index"`
	Ip           string `json:"ip" gorm:"type:varchar(64);default:''"`
	CreatedAt    int64  `json:"created_at" gorm:"autoCreateTime;index"`
	ReviewedAt   int64  `json:"reviewed_at" gorm:"type:bigint;default:0"`
}

func (ComplianceLog) TableName() string { return "compliance_logs" }

type Complaint struct {
	Id        int    `json:"id"`
	UserId    int    `json:"user_id" gorm:"index"`
	Type      string `json:"type" gorm:"type:varchar(32);not null;index"`
	Content   string `json:"content" gorm:"type:text;not null"`
	Status    string `json:"status" gorm:"type:varchar(32);not null;default:'pending';index"`
	HandlerId int    `json:"handler_id" gorm:"index"`
	Result    string `json:"result" gorm:"type:text"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime;index"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Complaint) TableName() string { return "complaints" }

type DataRequest struct {
	Id        int    `json:"id"`
	UserId    int    `json:"user_id" gorm:"not null;index"`
	Type      string `json:"type" gorm:"type:varchar(32);not null;index"`
	Status    string `json:"status" gorm:"type:varchar(32);not null;default:'pending';index"`
	Reason    string `json:"reason" gorm:"type:text"`
	HandlerId int    `json:"handler_id" gorm:"index"`
	Result    string `json:"result" gorm:"type:text"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime;index"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (DataRequest) TableName() string { return "data_requests" }

type AdminAuditLog struct {
	Id         int64  `json:"id"`
	AdminId    int    `json:"admin_id" gorm:"not null;index"`
	Action     string `json:"action" gorm:"type:varchar(128);not null;index"`
	TargetType string `json:"target_type" gorm:"type:varchar(64);default:'';index"`
	TargetId   string `json:"target_id" gorm:"type:varchar(128);default:'';index"`
	Ip         string `json:"ip" gorm:"type:varchar(64);default:''"`
	UserAgent  string `json:"user_agent" gorm:"type:varchar(512);default:''"`
	Detail     string `json:"detail" gorm:"type:text"`
	CreatedAt  int64  `json:"created_at" gorm:"autoCreateTime;index"`
}

func (AdminAuditLog) TableName() string { return "admin_audit_logs" }

type BlockedIP struct {
	Id        int    `json:"id"`
	Cidr      string `json:"cidr" gorm:"type:varchar(64);not null;uniqueIndex"`
	Reason    string `json:"reason" gorm:"type:varchar(255);default:''"`
	Status    int    `json:"status" gorm:"type:int;not null;default:1;index"`
	ExpiresAt int64  `json:"expires_at" gorm:"type:bigint;default:0;index"`
	CreatedBy int    `json:"created_by" gorm:"index"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (BlockedIP) TableName() string { return "blocked_ips" }

// TokenSecret stores only a one-way lookup hash and display metadata.
type TokenSecret struct {
	Id        int    `json:"id"`
	TokenId   int    `json:"token_id" gorm:"not null;uniqueIndex"`
	KeyHash   string `json:"-" gorm:"type:char(64);not null;uniqueIndex"`
	KeyPrefix string `json:"key_prefix" gorm:"type:varchar(16);default:''"`
	KeySuffix string `json:"key_suffix" gorm:"type:varchar(16);default:''"`
	Version   int    `json:"version" gorm:"not null;default:1"`
	CreatedAt int64  `json:"created_at" gorm:"autoCreateTime"`
	RotatedAt int64  `json:"rotated_at" gorm:"type:bigint;default:0"`
}

func (TokenSecret) TableName() string { return "token_secrets" }

type ChannelSecret struct {
	Id         int    `json:"id"`
	ChannelId  int    `json:"channel_id" gorm:"not null;uniqueIndex"`
	Ciphertext string `json:"-" gorm:"type:text;not null"`
	Nonce      string `json:"-" gorm:"type:varchar(128);not null"`
	KeyVersion int    `json:"key_version" gorm:"not null;default:1"`
	CreatedAt  int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

func (ChannelSecret) TableName() string { return "channel_secrets" }

type PaymentComplianceEvent struct {
	Id                    int64  `json:"id"`
	TradeNo               string `json:"trade_no" gorm:"type:varchar(255);not null;index"`
	Provider              string `json:"provider" gorm:"type:varchar(50);not null;index"`
	ProviderTransactionId string `json:"provider_transaction_id" gorm:"type:varchar(255);default:'';index"`
	EventType             string `json:"event_type" gorm:"type:varchar(64);not null;index"`
	Status                string `json:"status" gorm:"type:varchar(32);not null;index"`
	SignatureVerified     bool   `json:"signature_verified" gorm:"not null;default:false"`
	PayloadHash           string `json:"payload_hash" gorm:"type:char(64);default:''"`
	ClientIp              string `json:"client_ip" gorm:"type:varchar(64);default:''"`
	CreatedAt             int64  `json:"created_at" gorm:"autoCreateTime;index"`
}

func (PaymentComplianceEvent) TableName() string { return "payment_compliance_events" }

func migrateComplianceTables(db *gorm.DB) error {
	models := []interface{}{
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
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("migrate compliance tables: %w", err)
	}
	return nil
}
