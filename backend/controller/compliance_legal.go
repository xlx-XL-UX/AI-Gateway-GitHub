package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var supportedLegalDocumentTypes = map[string]struct{}{
	"user_agreement":      {},
	"privacy_policy":      {},
	"ai_disclaimer":       {},
	"minor_protection":    {},
	"cross_border":        {},
	"cross_border_notice": {},
}

type legalDocumentRequest struct {
	DocumentType string `json:"document_type"`
	Version      string `json:"version"`
	Title        string `json:"title"`
	Content      string `json:"content"`
}

type consentRequestItem struct {
	ConsentType string `json:"consent_type"`
	Version     string `json:"version"`
}

type recordConsentsRequest struct {
	Consents []consentRequestItem `json:"consents"`
}

func parsePositiveId(value string) (int, error) {
	id, err := strconv.Atoi(value)
	if err != nil || id <= 0 {
		return 0, errors.New("id must be a positive integer")
	}
	return id, nil
}

func legalContentHash(content string) string {
	return fmt.Sprintf("%x", common.Sha256Raw([]byte(content)))
}

func normalizeLegalDocumentRequest(req legalDocumentRequest) legalDocumentRequest {
	req.DocumentType = strings.TrimSpace(req.DocumentType)
	req.Version = strings.TrimSpace(req.Version)
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	return req
}

func validateLegalDocumentRequest(req legalDocumentRequest) error {
	if _, ok := supportedLegalDocumentTypes[req.DocumentType]; !ok {
		return errors.New("unsupported legal document type")
	}
	if req.Version == "" || len(req.Version) > 64 {
		return errors.New("version is required and must not exceed 64 characters")
	}
	if req.Title == "" || len(req.Title) > 255 {
		return errors.New("title is required and must not exceed 255 characters")
	}
	if req.Content == "" {
		return errors.New("content is required")
	}
	return nil
}

func GetCurrentLegalDocuments(c *gin.Context) {
	documents, err := model.GetPublishedLegalDocuments()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, documents)
}

func GetConsentStatus(c *gin.Context) {
	documents, err := model.GetPublishedLegalDocuments()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	consents, err := model.GetUserConsents(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}

	accepted := make(map[string]bool, len(consents))
	for _, consent := range consents {
		accepted[consent.ConsentType+"\x00"+consent.Version] = true
	}
	status := make([]gin.H, 0, len(documents))
	for _, document := range documents {
		status = append(status, gin.H{
			"consent_type": document.DocumentType,
			"version":      document.Version,
			"title":        document.Title,
			"accepted":     accepted[document.DocumentType+"\x00"+document.Version],
		})
	}
	common.ApiSuccess(c, status)
}

func RecordConsents(c *gin.Context) {
	var req recordConsentsRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Consents) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "consents are required"})
		return
	}

	documents, err := model.GetPublishedLegalDocuments()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	published := make(map[string]model.LegalDocument, len(documents))
	for _, document := range documents {
		published[document.DocumentType+"\x00"+document.Version] = document
	}

	now := common.GetTimestamp()
	userId := c.GetInt("id")
	records := make([]model.UserConsent, 0, len(req.Consents))
	seen := make(map[string]struct{}, len(req.Consents))
	for _, item := range req.Consents {
		item.ConsentType = strings.TrimSpace(item.ConsentType)
		item.Version = strings.TrimSpace(item.Version)
		key := item.ConsentType + "\x00" + item.Version
		document, ok := published[key]
		if !ok {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": "legal document version is not current"})
			return
		}
		if _, duplicate := seen[key]; duplicate {
			continue
		}
		seen[key] = struct{}{}
		evidence := fmt.Sprintf("%d|%s|%s|%d|%s", userId, item.ConsentType, item.Version, now, document.ContentHash)
		records = append(records, model.UserConsent{
			UserId:       userId,
			ConsentType:  item.ConsentType,
			Version:      item.Version,
			AcceptedAt:   now,
			Ip:           c.ClientIP(),
			UserAgent:    c.Request.UserAgent(),
			EvidenceHash: legalContentHash(evidence),
		})
	}
	if err := model.RecordUserConsents(records); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"recorded": len(records)})
}

func AdminListLegalDocuments(c *gin.Context) {
	documents, err := model.ListLegalDocuments()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, documents)
}

func AdminCreateLegalDocument(c *gin.Context) {
	var req legalDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid request"})
		return
	}
	req = normalizeLegalDocumentRequest(req)
	if err := validateLegalDocumentRequest(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	document := model.LegalDocument{
		DocumentType: req.DocumentType,
		Version:      req.Version,
		Title:        req.Title,
		Content:      req.Content,
		ContentHash:  legalContentHash(req.Content),
		CreatedBy:    c.GetInt("id"),
	}
	if err := model.CreateLegalDocument(&document); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, document)
}

func AdminUpdateLegalDocument(c *gin.Context) {
	id, err := parsePositiveId(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid document id"})
		return
	}
	var req legalDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid request"})
		return
	}
	req = normalizeLegalDocumentRequest(req)
	if err := validateLegalDocumentRequest(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	document := model.LegalDocument{
		Id:           id,
		DocumentType: req.DocumentType,
		Version:      req.Version,
		Title:        req.Title,
		Content:      req.Content,
		ContentHash:  legalContentHash(req.Content),
	}
	if err := model.UpdateDraftLegalDocument(&document); err != nil {
		if errors.Is(err, model.ErrPublishedLegalDocumentImmutable) {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
			return
		}
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, document)
}

func AdminPublishLegalDocument(c *gin.Context) {
	id, err := parsePositiveId(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid document id"})
		return
	}
	if err := model.PublishLegalDocument(id); err != nil {
		if errors.Is(err, model.ErrPublishedLegalDocumentImmutable) || errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
			return
		}
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"id": id, "status": model.LegalDocumentStatusPublished})
}

func AdminListUserConsents(c *gin.Context) {
	query := model.DB.Model(&model.UserConsent{})
	if userId, err := strconv.Atoi(c.Query("user_id")); err == nil && userId > 0 {
		query = query.Where("user_id = ?", userId)
	}
	if consentType := strings.TrimSpace(c.Query("consent_type")); consentType != "" {
		query = query.Where("consent_type = ?", consentType)
	}
	var consents []model.UserConsent
	if err := query.Order("accepted_at desc").Limit(1000).Find(&consents).Error; err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, consents)
}
