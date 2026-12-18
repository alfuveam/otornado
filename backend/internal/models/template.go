package models

import "time"

// TemplateSkill represents a customizable AI prompt skill attached to a template or report.
type TemplateSkill struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PromptText string `json:"promptText"`
	// Language limits the skill to one language version; empty means all.
	Language string `json:"language,omitempty"`
}

// Template is a reusable, public document pattern. Its pages are stored as a
// snapshot, so later edits to the source report never change the pattern.
type Template struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	SearchText     string          `json:"-"`
	SourceReportID string          `json:"sourceReportId"`
	CreatedByID    string          `json:"createdById"`
	CreatedBy      User            `json:"createdBy"`
	Pages          []ReportPage    `json:"pages"`
	Skills         []TemplateSkill `json:"skills"`
	Translations   Translations    `json:"translations"`
	DocumentType   string          `json:"documentType"`
	// Language is the language the model is written in (pt-BR, en or es).
	Language      string  `json:"language"`
	PaperWidthMM  float64 `json:"paperWidthMm"`
	PaperHeightMM float64 `json:"paperHeightMm"`
	// Version is the number of the currently published TemplateVersion.
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CreateTemplateRequest struct {
	ReportID    string          `json:"reportId"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Skills      []TemplateSkill `json:"skills"`
	// Language is optional; when empty the source report's language is used.
	Language string `json:"language"`
}

// TemplateVersion is an immutable snapshot of a template. A new one is stored
// every time the template changes (edit, publish from the editor or restore),
// so authors can review and roll back previous states.
type TemplateVersion struct {
	ID            string          `json:"id"`
	TemplateID    string          `json:"templateId"`
	Version       int             `json:"version"`
	Title         string          `json:"title"`
	Description   string          `json:"description"`
	Note          string          `json:"note"`
	Pages         []ReportPage    `json:"pages"`
	Skills        []TemplateSkill `json:"skills"`
	Translations  Translations    `json:"translations"`
	DocumentType  string          `json:"documentType"`
	Language      string          `json:"language"`
	PaperWidthMM  float64         `json:"paperWidthMm"`
	PaperHeightMM float64         `json:"paperHeightMm"`
	CreatedByID   string          `json:"createdById"`
	CreatedBy     User            `json:"createdBy"`
	CreatedAt     time.Time       `json:"createdAt"`
}

type UpdateTemplateRequest struct {
	// Title, Description and Skills are optional: omitted values are kept
	// (publishing from the editor only touches the document content).
	Title       string  `json:"title"`
	Description *string `json:"description"`
	// Skills is optional: nil keeps the current skills (publishing from the
	// editor only touches the document content).
	Skills *[]TemplateSkill `json:"skills"`
	// Language is optional: empty keeps the current language, or takes the
	// final text's language when ReportID is supplied.
	Language string `json:"language"`
	// Note is an optional description of what changed in this version.
	Note string `json:"note"`
	// ReportID is optional. When supplied, the model's document content and
	// page format are refreshed from that final text.
	ReportID string `json:"reportId"`
}
