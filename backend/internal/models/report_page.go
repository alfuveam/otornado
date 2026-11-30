package models

import "time"

type ReportPage struct {
	ID              string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	ReportID        string `gorm:"not null;index;type:uuid" json:"reportId"`
	Title           string `json:"title"`
	SectionTitle    string `json:"sectionTitle"`
	SubSectionTitle string `json:"subSectionTitle"`
	// Language of the version this page belongs to (pt-BR, en or es). A
	// document keeps one ordered list of pages per language.
	Language  string    `gorm:"type:varchar(10);not null;default:'pt-BR';index" json:"language"`
	Content   string    `json:"content"`
	PageOrder int       `json:"pageOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
