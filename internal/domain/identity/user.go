package identity

import (
	"errors"
	"strings"
	"time"
)

type Role string

const (
	RoleBandMember Role = "band_member"
	RoleVenueOwner Role = "venue_owner"
	RoleVenueAdmin Role = "venue_admin"
	RoleModerator  Role = "moderator"
)

type User struct {
	ID, Email, DisplayName string
	Roles                  []Role
	PasswordHash           string
	RefreshRevokedAt       *time.Time
	CreatedAt              time.Time
}

func NewUser(id, email, name, hash string, now time.Time) (User, error) {
	if id == "" || !strings.Contains(email, "@") || name == "" || hash == "" {
		return User{}, errors.New("invalid user")
	}
	return User{ID: id, Email: strings.ToLower(email), DisplayName: name, PasswordHash: hash, CreatedAt: now.UTC()}, nil
}
func (u User) HasRole(role Role) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}
func (u *User) RevokeRefresh(now time.Time) { t := now.UTC(); u.RefreshRevokedAt = &t }
