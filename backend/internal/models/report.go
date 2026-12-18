package models

import "time"

type GenerateRequest struct {
	Provider string `json:"provider"`
	APIKey   string `json:"apiKey"`
	Model    string `json:"model"`
	Text     string `json:"text"`
	Image    string `json:"image"` // base64
	// Language of the document (pt-BR, en or es); the AI writes in it.
	Language string `json:"language"`
}

type GenerateResponse struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishText string `json:"publishText"`
}

type Report struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	PublishText string `json:"publishText"`
	IsPublic    bool   `json:"isPublic"`
	IsBlocked   bool   `json:"isBlocked"`
	BlockReason string `json:"blockReason"`
	// TemplateID identifies a final document created from a community pattern.
	// Empty means it was written from scratch.
	TemplateID *string   `json:"templateId"`
	Template   *Template `json:"template"`
	// EditingTemplateID marks the private working draft of a community model.
	// Its title, description, custom skills and pages are what gets published
	// as the model's next version. Only set by the server.
	EditingTemplateID *string `json:"editingTemplateId"`
	DocumentType      string  `json:"documentType"`
	// Language is the language the document is written in (pt-BR, en or es),
	// independent of the interface language of whoever opens it.
	Language      string  `json:"language"`
	PaperWidthMM  float64 `json:"paperWidthMm"`
	PaperHeightMM float64 `json:"paperHeightMm"`

	CreatedByID string `json:"createdById"`
	CreatedBy   User   `json:"createdBy"`

	Editors      []User          `json:"editors"`
	Pages        []ReportPage    `json:"pages"`
	CustomSkills []TemplateSkill `json:"customSkills"`
	// Translations holds the title/description of every language version.
	Translations Translations `json:"translations"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
