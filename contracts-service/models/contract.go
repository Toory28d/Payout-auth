package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ContractStatus string

const (
	StatusDraft     ContractStatus = "draft"
	StatusSent      ContractStatus = "sent"
	StatusSigned    ContractStatus = "signed"
	StatusActive    ContractStatus = "active"
	StatusClosed    ContractStatus = "closed"
	StatusCancelled ContractStatus = "cancelled"
)

var ValidStatuses = map[ContractStatus]bool{
	StatusDraft:     true,
	StatusSent:      true,
	StatusSigned:    true,
	StatusActive:    true,
	StatusClosed:    true,
	StatusCancelled: true,
}

// AllowedTransitions описывает допустимые переходы статусов.
// Ключ — текущий статус, значение — список допустимых следующих.
var AllowedTransitions = map[ContractStatus][]ContractStatus{
	StatusDraft:     {StatusSent, StatusCancelled},
	StatusSent:      {StatusSigned, StatusCancelled},
	StatusSigned:    {StatusActive, StatusCancelled},
	StatusActive:    {StatusClosed, StatusCancelled},
	StatusClosed:    {},
	StatusCancelled: {},
}

type Contract struct {
	ID             uint           `json:"id"              gorm:"primaryKey;autoIncrement"`
	ContractNumber string         `json:"contract_number" gorm:"uniqueIndex;not null"`
	Subject        string         `json:"subject"         gorm:"not null"`
	Amount         float64        `json:"amount"          gorm:"type:decimal(12,2);not null"`
	Status         ContractStatus `json:"status"          gorm:"type:varchar(20);default:'draft'"`
	SignedAt        *time.Time     `json:"signed_at,omitempty"`
	FileURL        *string        `json:"file_url,omitempty"`
	CreatedAt      time.Time      `json:"created_at"      gorm:"autoCreateTime"`
	CompanyID      uint           `json:"company_id"      gorm:"not null;index"`
	ContractorID   uint           `json:"contractor_id"   gorm:"not null;index"`
	TemplateID     *uint          `json:"template_id,omitempty"`
}

func (Contract) TableName() string { return "contracts" }

// GenerateContractNumber формирует номер вида CMP{company_id}-{year}-{seq:04d}
func GenerateContractNumber(db *gorm.DB, companyID uint) string {
	year := time.Now().Year()
	var count int64
	db.Model(&Contract{}).
		Where("company_id = ? AND EXTRACT(YEAR FROM created_at) = ?", companyID, year).
		Count(&count)
	return fmt.Sprintf("CMP%d-%d-%04d", companyID, year, count+1)
}

// CanTransitionTo проверяет, допустим ли переход статуса.
func (c *Contract) CanTransitionTo(next ContractStatus) bool {
	for _, allowed := range AllowedTransitions[c.Status] {
		if allowed == next {
			return true
		}
	}
	return false
}
