package models

import "time"

type User struct {
	ID         string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name       string    `json:"name"`
	Email      string    `gorm:"uniqueIndex" json:"email"`
	Password   string    `json:"-"` // Omit password from JSON serialization
	Role       string    `json:"role"` // ex: admin, user
	Provider   string    `json:"provider"`   // e.g. "google", "github"
	ProviderID string    `json:"providerId"` // External OAuth ID
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
