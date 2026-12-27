package models

import "time"

const (
	RoleUser             = 1
	RoleCommunityManager = 2
	RoleAdmin            = 3
)

type User struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Email               string    `json:"email"`
	Password            string    `json:"-"` // Omit password from JSON serialization
	Role                int       `json:"role"`       // 1: user, 2: community_manager, 3: admin
	Provider            string    `json:"provider"`   // e.g. "google", "github"
	ProviderID          string    `json:"providerId"` // External OAuth ID
	IsBlocked           bool      `json:"isBlocked"`
	BlockReason         string    `json:"blockReason"`
	HidePDFsWhenBlocked bool      `json:"hidePdfsWhenBlocked"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// Author é o autor mostrado em relatórios e modelos, que são públicos: só id e nome.
// Email só é preenchido na lista da administração.
type Author struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	Email               string `json:"email,omitempty"`
	IsBlocked           bool   `json:"-"`
	HidePDFsWhenBlocked bool   `json:"-"`
}
