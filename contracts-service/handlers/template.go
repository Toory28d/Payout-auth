package handlers

import (
	"net/http"
	"strconv"

	"contracts-service/middleware"
	"contracts-service/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TemplateHandler struct {
	DB *gorm.DB
}

type CreateTemplateRequest struct {
	Name         string `json:"name"          binding:"required"`
	BodyTemplate string `json:"body_template" binding:"required"`
}

// POST /api/contracts/templates/
func (h *TemplateHandler) Create(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil || user.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req CreateTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tpl := models.ContractTemplate{
		Name:         req.Name,
		BodyTemplate: req.BodyTemplate,
		CompanyID:    uint(*user.CompanyID),
	}

	if err := h.DB.Create(&tpl).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create template"})
		return
	}

	c.JSON(http.StatusCreated, tpl)
}

// GET /api/contracts/templates/
func (h *TemplateHandler) List(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil || user.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var templates []models.ContractTemplate
	if err := h.DB.Where("company_id = ?", *user.CompanyID).Find(&templates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch templates"})
		return
	}

	c.JSON(http.StatusOK, templates)
}

// GET /api/contracts/templates/:id/
func (h *TemplateHandler) GetByID(c *gin.Context) {
	user, err := middleware.GetUser(c)
	if err != nil || user.CompanyID == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid template ID"})
		return
	}

	var tpl models.ContractTemplate
	if err := h.DB.Where("id = ? AND company_id = ?", id, *user.CompanyID).First(&tpl).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Template not found"})
		return
	}

	c.JSON(http.StatusOK, tpl)
}
