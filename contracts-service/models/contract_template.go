package models

import "time"

// ContractTemplate хранит шаблон договора ГПХ.
// Плейсхолдеры в body_template: {{contract_number}}, {{company_name}},
// {{contractor_name}}, {{amount}}, {{subject}}, {{date}}
type ContractTemplate struct {
	ID           uint      `json:"id"            gorm:"primaryKey;autoIncrement"`
	Name         string    `json:"name"          gorm:"not null"`
	BodyTemplate string    `json:"body_template" gorm:"type:text;not null"`
	CreatedAt    time.Time `json:"created_at"    gorm:"autoCreateTime"`
	CompanyID    uint      `json:"company_id"    gorm:"not null;index"`
}

func (ContractTemplate) TableName() string { return "contract_templates" }
