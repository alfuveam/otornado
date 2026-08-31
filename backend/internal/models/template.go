package models

import "time"

// Template is a reusable, public document pattern. Its pages are stored as a
// snapshot, so later edits to the source report never change the pattern.
type Template struct {
	ID             string       `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Title          string       `json:"title"`
	Description    string       `json:"description"`
	SearchText     string       `gorm:"type:text" json:"-"`
	SourceReportID string       `gorm:"type:uuid" json:"sourceReportId"`
	CreatedByID    string       `gorm:"type:uuid;not null;index" json:"createdById"`
	CreatedBy      User         `gorm:"foreignKey:CreatedByID" json:"createdBy"`
	Pages          []ReportPage `gorm:"type:jsonb;serializer:json" json:"pages"`
	DocumentType   string       `gorm:"default:'boletim'" json:"documentType"`
	PaperWidthMM   float64      `gorm:"default:210" json:"paperWidthMm"`
	PaperHeightMM  float64      `gorm:"default:297" json:"paperHeightMm"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
}

type CreateTemplateRequest struct {
	ReportID    string `json:"reportId"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateTemplateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	// ReportID is optional. When supplied, the model's document content and
	// page format are refreshed from that final text.
	ReportID string `json:"reportId"`
}
