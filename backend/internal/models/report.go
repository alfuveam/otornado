package models

import "time"

type GenerateRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
	Text     string `json:"text"`
	Image    string `json:"image"` // base64
}

type GenerateResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishText string `json:"publishText"`
}

type Report struct {
	ID          string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishText string `json:"publishText"`
	IsPublic    bool   `gorm:"default:false" json:"isPublic"`
	IsBlocked   bool   `gorm:"default:false" json:"isBlocked"`
	BlockReason string `gorm:"default:''" json:"blockReason"`
	// TemplateID identifies a final document created from a community pattern.
	// Empty means it was written from scratch.
	TemplateID *string   `gorm:"type:uuid;index" json:"templateId"`
	Template   *Template `gorm:"foreignKey:TemplateID" json:"template"`
	// EditingTemplateID marks the private working draft of a community model.
	// Its title, description, custom skills and pages are what gets published
	// as the model's next version. Only set by the server.
	EditingTemplateID *string `gorm:"type:uuid;index" json:"editingTemplateId"`
	DocumentType      string  `gorm:"default:'boletim'" json:"documentType"`
	PaperWidthMM      float64 `gorm:"default:210" json:"paperWidthMm"`
	PaperHeightMM     float64 `gorm:"default:297" json:"paperHeightMm"`

	CreatedByID string `gorm:"type:uuid" json:"createdById"`
	CreatedBy   User   `gorm:"foreignKey:CreatedByID" json:"createdBy"`

	Editors      []User          `gorm:"many2many:report_editors;" json:"editors"`
	Pages        []ReportPage    `gorm:"foreignKey:ReportID;constraint:OnDelete:CASCADE;" json:"pages"`
	CustomSkills []TemplateSkill `gorm:"column:custom_skills;type:jsonb;serializer:json" json:"customSkills"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
