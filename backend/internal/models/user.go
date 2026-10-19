package models

import "time"

const (
	RoleUser             = 1
	RoleCommunityManager = 2
	RoleAdmin            = 3
)

type User struct {
	ID                   string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name                 string    `json:"name"`
	Email                string    `gorm:"uniqueIndex" json:"email"`
	Password             string    `json:"-"` // Omit password from JSON serialization
	Role                 int       `gorm:"default:1" json:"role"` // 1: user, 2: community_manager, 3: admin
	Provider             string    `json:"provider"`   // e.g. "google", "github"
	ProviderID           string    `json:"providerId"` // External OAuth ID
	IsBlocked            bool      `gorm:"default:false" json:"isBlocked"`
	BlockReason          string    `gorm:"default:''" json:"blockReason"`
	HidePDFsWhenBlocked bool      `gorm:"column:hide_pdfs_when_blocked;default:false" json:"hidePdfsWhenBlocked"` // sem column: o GORM gera hide_pd_fs_when_blocked
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}
