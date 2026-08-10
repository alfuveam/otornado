package models

import "time"

type ReportPage struct {
	ID              string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	ReportID        string    `gorm:"not null;index;type:uuid" json:"reportId"`
	Title           string    `json:"title"`
	SectionTitle    string    `json:"sectionTitle"`
	SubSectionTitle string    `json:"subSectionTitle"`
	Content         string    `json:"content"`
	PageOrder       int       `json:"pageOrder"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
