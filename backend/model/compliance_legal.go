package model

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrPublishedLegalDocumentImmutable = errors.New("published legal document is immutable")

var internalTestLegalDocuments = []LegalDocument{
	{DocumentType: "user_agreement", Version: "internal-test-v1", Title: "内部测试用户协议", Content: "本系统为内部测试版本，仅限受邀用户进行功能验证。用户不得转借账号、公开传播测试密钥或将服务用于违法违规活动。测试功能、额度和数据可能调整；正式上线前将发布正式协议版本。"},
	{DocumentType: "privacy_policy", Version: "internal-test-v1", Title: "内部测试隐私政策", Content: "内部测试期间仅收集账号信息、登录安全信息、API 调用计量信息、必要请求日志和合规审计记录，用于身份验证、安全防护、故障排查和测试统计。不会因测试目的向无关第三方出售个人信息。"},
	{DocumentType: "ai_disclaimer", Version: "internal-test-v1", Title: "AI 生成内容免责声明", Content: "AI 生成内容可能不准确、不完整或不适当，不构成医疗、法律、金融等专业意见。用户应核验生成结果，不得利用系统生成或传播违法、有害、侵权、虚假或危害未成年人的内容。"},
	{DocumentType: "cross_border_notice", Version: "internal-test-v1", Title: "海外模型数据出境提示", Content: "调用标记为海外的模型时，请求内容可能被传输至境外服务商处理。内部测试环境默认关闭海外渠道；后续启用时，用户须在调用前单独确认本提示。请勿提交国家秘密、敏感个人信息或未经授权的数据。"},
}

// BootstrapInternalTestLegalDocuments publishes conservative test-only text
// only when a document type has no published version. Admin-authored versions
// always take precedence and are never overwritten.
func BootstrapInternalTestLegalDocuments() error {
	for _, template := range internalTestLegalDocuments {
		var count int64
		if err := DB.Model(&LegalDocument{}).Where("document_type = ? AND status = ?", template.DocumentType, LegalDocumentStatusPublished).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		digest := sha256.Sum256([]byte(template.Content))
		template.ContentHash = fmt.Sprintf("%x", digest)
		if err := CreateLegalDocument(&template); err != nil {
			return err
		}
		if err := PublishLegalDocument(template.Id); err != nil {
			return err
		}
	}
	return nil
}

func GetLegalDocumentById(id int) (*LegalDocument, error) {
	var document LegalDocument
	if err := DB.First(&document, id).Error; err != nil {
		return nil, err
	}
	return &document, nil
}

func ListLegalDocuments() ([]LegalDocument, error) {
	var documents []LegalDocument
	err := DB.Order("document_type asc, id desc").Find(&documents).Error
	return documents, err
}

func GetPublishedLegalDocuments() ([]LegalDocument, error) {
	var documents []LegalDocument
	err := DB.Where("status = ?", LegalDocumentStatusPublished).
		Order("document_type asc, published_at desc").Find(&documents).Error
	return documents, err
}

func CreateLegalDocument(document *LegalDocument) error {
	if document == nil {
		return errors.New("legal document is nil")
	}
	document.Status = LegalDocumentStatusDraft
	document.PublishedAt = 0
	return DB.Create(document).Error
}

func UpdateDraftLegalDocument(document *LegalDocument) error {
	if document == nil || document.Id == 0 {
		return errors.New("invalid legal document")
	}
	result := DB.Model(&LegalDocument{}).
		Where("id = ? AND status = ?", document.Id, LegalDocumentStatusDraft).
		Updates(map[string]interface{}{
			"document_type": document.DocumentType,
			"version":       document.Version,
			"title":         document.Title,
			"content":       document.Content,
			"content_hash":  document.ContentHash,
			"updated_at":    common.GetTimestamp(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrPublishedLegalDocumentImmutable
	}
	return nil
}

func PublishLegalDocument(id int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var document LegalDocument
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&document, id).Error; err != nil {
			return err
		}
		if document.Status != LegalDocumentStatusDraft {
			return ErrPublishedLegalDocumentImmutable
		}

		now := common.GetTimestamp()
		if err := tx.Model(&LegalDocument{}).
			Where("document_type = ? AND status = ?", document.DocumentType, LegalDocumentStatusPublished).
			Updates(map[string]interface{}{
				"status":     LegalDocumentStatusArchived,
				"updated_at": now,
			}).Error; err != nil {
			return err
		}

		return tx.Model(&LegalDocument{}).Where("id = ?", id).Updates(map[string]interface{}{
			"status":       LegalDocumentStatusPublished,
			"published_at": now,
			"updated_at":   now,
		}).Error
	})
}

func GetUserConsents(userId int) ([]UserConsent, error) {
	var consents []UserConsent
	err := DB.Where("user_id = ?", userId).Order("accepted_at desc").Find(&consents).Error
	return consents, err
}

func RecordUserConsents(consents []UserConsent) error {
	if len(consents) == 0 {
		return nil
	}
	return DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&consents).Error
}

func GetMissingCurrentConsents(userId int, consentTypes []string) ([]LegalDocument, error) {
	if len(consentTypes) == 0 {
		return []LegalDocument{}, nil
	}
	var documents []LegalDocument
	if err := DB.Where("status = ? AND document_type IN ?", LegalDocumentStatusPublished, consentTypes).
		Order("document_type asc").Find(&documents).Error; err != nil {
		return nil, err
	}
	if len(documents) == 0 {
		return []LegalDocument{}, nil
	}

	var consents []UserConsent
	if err := DB.Where("user_id = ? AND consent_type IN ?", userId, consentTypes).Find(&consents).Error; err != nil {
		return nil, err
	}
	accepted := make(map[string]struct{}, len(consents))
	for _, consent := range consents {
		accepted[consent.ConsentType+"\x00"+consent.Version] = struct{}{}
	}

	missing := make([]LegalDocument, 0)
	for _, document := range documents {
		if _, ok := accepted[document.DocumentType+"\x00"+document.Version]; !ok {
			missing = append(missing, document)
		}
	}
	return missing, nil
}

func HasAcceptedCurrentConsent(userId int, consentType string) (bool, bool, error) {
	consentType = strings.TrimSpace(consentType)
	var document LegalDocument
	err := DB.Where("document_type = ? AND status = ?", consentType, LegalDocumentStatusPublished).
		Order("published_at desc").First(&document).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	var count int64
	err = DB.Model(&UserConsent{}).Where(
		"user_id = ? AND consent_type = ? AND version = ?",
		userId, consentType, document.Version,
	).Count(&count).Error
	return true, count > 0, err
}
