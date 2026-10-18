package models

import "time"

// CodeHash identifies a browser secret within one survey; legacy individual records remain preserved.
type SurveyParticipant struct {
	SurveyID    string     `gorm:"index" json:"surveyId"`
	Fingerprint string     `gorm:"size:64;index" json:"fingerprint"`
	ID          string     `gorm:"primaryKey;size:36" json:"id"`
	CodeHash    string     `gorm:"uniqueIndex;size:64;not null" json:"-"`
	Definition  string     `gorm:"type:jsonb;not null" json:"definition"`
	Version     string     `json:"version"`
	Answers     string     `gorm:"type:jsonb;not null;default:'{}'" json:"answers"`
	CreatedAt   time.Time  `json:"createdAt"`
	StartsAt    *time.Time `json:"startsAt"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	ConsentedAt *time.Time `json:"consentedAt"`
	SubmittedAt *time.Time `json:"submittedAt"`
	Revoked     bool       `json:"revoked"`
}

type SurveyEvent struct {
	ID            string    `gorm:"primaryKey;size:36" json:"id"`
	ParticipantID string    `gorm:"index;not null" json:"participantId"`
	SessionID     string    `json:"sessionId"`
	Kind          string    `json:"kind"`
	QuestionID    string    `json:"questionId"`
	Payload       string    `gorm:"type:jsonb;not null" json:"payload"`
	CreatedAt     time.Time `gorm:"index" json:"receivedAt"`
}

// Editable templates; issued invitations retain immutable snapshots.
type SurveyTemplate struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	Definition string    `gorm:"type:jsonb;not null" json:"definition"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// One shared access code per template. Never include Code in research exports.
type SurveyAccess struct {
	ID         string     `gorm:"primaryKey;size:36" json:"id"`
	TemplateID string     `gorm:"uniqueIndex;not null" json:"templateId"`
	Code       string     `gorm:"uniqueIndex;size:48;not null" json:"-"`
	Definition string     `gorm:"type:jsonb;not null" json:"definition"`
	Version    string     `json:"version"`
	StartsAt   *time.Time `json:"startsAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	Revoked    bool       `json:"revoked"`
	CreatedAt  time.Time  `json:"createdAt"`
}
