package models

import "time"

// CodeHash identifies a browser secret within one survey; legacy individual records remain preserved.
type SurveyParticipant struct {
	SurveyID    string     `json:"surveyId"`
	Fingerprint string     `json:"fingerprint"`
	ID          string     `json:"id"`
	CodeHash    string     `json:"-"`
	Definition  string     `json:"definition"`
	Version     string     `json:"version"`
	Answers     string     `json:"answers"`
	CreatedAt   time.Time  `json:"createdAt"`
	StartsAt    *time.Time `json:"startsAt"`
	ExpiresAt   time.Time  `json:"expiresAt"`
	ConsentedAt *time.Time `json:"consentedAt"`
	SubmittedAt *time.Time `json:"submittedAt"`
	Revoked     bool       `json:"revoked"`
}

type SurveyEvent struct {
	ID            string    `json:"id"`
	ParticipantID string    `json:"participantId"`
	SessionID     string    `json:"sessionId"`
	Kind          string    `json:"kind"`
	QuestionID    string    `json:"questionId"`
	Payload       string    `json:"payload"`
	CreatedAt     time.Time `json:"receivedAt"`
}

// Editable templates; issued invitations retain immutable snapshots.
type SurveyTemplate struct {
	ID         string    `json:"id"`
	Definition string    `json:"definition"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// One shared access code per template. Never include Code in research exports.
type SurveyAccess struct {
	ID         string     `json:"id"`
	TemplateID string     `json:"templateId"`
	Code       string     `json:"-"`
	Definition string     `json:"definition"`
	Version    string     `json:"version"`
	StartsAt   *time.Time `json:"startsAt"`
	ExpiresAt  time.Time  `json:"expiresAt"`
	Revoked    bool       `json:"revoked"`
	CreatedAt  time.Time  `json:"createdAt"`
}
