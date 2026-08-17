package models

import "time"

type GenerateRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"apiKey"`
	Text     string `json:"text"`
	Image    string `json:"image"` // base64
}

type GenerateResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishText string `json:"publishText"`
}

type Report struct {
	ID          string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PublishText string    `json:"publishText"`
	IsPublic    bool      `gorm:"default:false" json:"isPublic"`
	IsBlocked   bool      `gorm:"default:false" json:"isBlocked"`
	BlockReason string    `gorm:"default:''" json:"blockReason"`

	CreatedByID string    `gorm:"type:uuid" json:"createdById"`
	CreatedBy   User      `gorm:"foreignKey:CreatedByID" json:"createdBy"`
	
	Editors     []User       `gorm:"many2many:report_editors;" json:"editors"`
	Pages       []ReportPage `gorm:"foreignKey:ReportID;constraint:OnDelete:CASCADE;" json:"pages"`

	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
