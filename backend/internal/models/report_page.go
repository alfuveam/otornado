package models

import "time"

type ReportPage struct {
	ID              string `json:"id"`
	ReportID        string `json:"reportId"`
	Title           string `json:"title"`
	SectionTitle    string `json:"sectionTitle"`
	SubSectionTitle string `json:"subSectionTitle"`
	// Language of the version this page belongs to (pt-BR, en or es). A
	// document keeps one ordered list of pages per language.
	Language  string    `json:"language"`
	Content   string    `json:"content"`
	PageOrder int       `json:"pageOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
