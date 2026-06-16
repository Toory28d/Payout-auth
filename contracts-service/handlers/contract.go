package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"contracts-service/middleware"
	"contracts-service/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ContractHandler struct {
	DB *gorm.DB
}

// ─── Request structs ──────────────────────────────────────────────────────────

type CreateContractRequest struct {
	ContractorID uint    `json:"contractor_id" binding:"required"`
	Subject      string  `json:"subject"       binding:"required"`
	Amount       float64 `json:"amount"        binding:"required,gt=0"`
	TemplateID   *uint   `json:"template_id"`
}

type UpdateStatusRequest struct {
	Status models.ContractStatus `json:"status" binding:"required"`
}

// ─── Handlers ────────────────────────────────────────────────────────────────

// POST /api/contracts/
func (h *ContractHandler) Create(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil || user.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req CreateContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Проверяем, что шаблон принадлежит компании (если указан)
	if req.TemplateID != nil {
		var tpl models.ContractTemplate
		if err := h.DB.Where("id = ? AND company_id = ?", *req.TemplateID, *user.CompanyID).
			First(&tpl).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Template not found or doesn't belong to your company"})
			return
		}
	}

	contract := models.Contract{
		ContractNumber: models.GenerateContractNumber(h.DB, uint(*user.CompanyID)),
		Subject:        req.Subject,
		Amount:         req.Amount,
		Status:         models.StatusDraft,
		CompanyID:      uint(*user.CompanyID),
		ContractorID:   req.ContractorID,
		TemplateID:     req.TemplateID,
	}

	if err := h.DB.Create(&contract).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create contract"})
		return
	}

	c.JSON(http.StatusCreated, contract)
}

// GET /api/contracts/
// Админ видит все контракты компании, контрактор — только свои
func (h *ContractHandler) List(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var contracts []models.Contract
	query := h.DB.Model(&models.Contract{})

	if user.Role == "admin" && user.CompanyID != nil {
		query = query.Where("company_id = ?", *user.CompanyID)
	} else {
		// contractor — только свои
		query = query.Where("contractor_id = ?", user.ID)
	}

	if err := query.Order("created_at DESC").Find(&contracts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch contracts"})
		return
	}

	c.JSON(http.StatusOK, contracts)
}

// GET /api/contracts/:id/
func (h *ContractHandler) GetByID(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contract ID"})
		return
	}

	var contract models.Contract
	query := h.DB.Where("id = ?", id)

	// Ограничиваем доступ: admin видит контракты компании, contractor — только свои
	if user.Role == "admin" && user.CompanyID != nil {
		query = query.Where("company_id = ?", *user.CompanyID)
	} else {
		query = query.Where("contractor_id = ?", user.ID)
	}

	if err := query.First(&contract).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contract not found"})
		return
	}

	c.JSON(http.StatusOK, contract)
}

// PATCH /api/contracts/:id/sign/
// Подписание контракта — только contractor, статус должен быть "sent"
func (h *ContractHandler) Sign(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contract ID"})
		return
	}

	var contract models.Contract
	if err := h.DB.First(&contract, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contract not found"})
		return
	}

	// Только сам контрактор может подписать
	if uint(user.ID) != contract.ContractorID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Only the assigned contractor can sign this contract"})
		return
	}

	if contract.Status != models.StatusSent {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Cannot sign contract with status '%s'. Contract must be in 'sent' status", contract.Status),
		})
		return
	}

	now := time.Now()
	updates := map[string]any{
		"status":    models.StatusSigned,
		"signed_at": now,
	}

	if err := h.DB.Model(&contract).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sign contract"})
		return
	}

	contract.Status = models.StatusSigned
	contract.SignedAt = &now

	c.JSON(http.StatusOK, contract)
}

// PATCH /api/contracts/:id/status/
// Смена статуса — только admin, с проверкой допустимых переходов
func (h *ContractHandler) UpdateStatus(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil || user.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid contract ID"})
		return
	}

	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !models.ValidStatuses[req.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid status: %s", req.Status)})
		return
	}

	var contract models.Contract
	if err := h.DB.Where("id = ? AND company_id = ?", id, *user.CompanyID).First(&contract).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contract not found"})
		return
	}

	// Проверяем допустимость перехода
	if !contract.CanTransitionTo(req.Status) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf(
				"Cannot transition from '%s' to '%s'. Allowed: %v",
				contract.Status, req.Status,
				models.AllowedTransitions[contract.Status],
			),
		})
		return
	}

	updates := map[string]any{"status": req.Status}

	// При переходе в signed ставим signed_at если не стоит
	if req.Status == models.StatusSigned && contract.SignedAt == nil {
		now := time.Now()
		updates["signed_at"] = now
	}

	if err := h.DB.Model(&contract).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update contract status"})
		return
	}

	contract.Status = req.Status
	c.JSON(http.StatusOK, contract)
}
