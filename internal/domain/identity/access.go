package identity

import "errors"

type ResourceOwner struct {
	OwnerID  string
	AdminIDs map[string]bool
}

func (r ResourceOwner) CanManage(userID string) bool {
	return userID == r.OwnerID || r.AdminIDs[userID]
}
func RequireManage(resource ResourceOwner, userID string) error {
	if !resource.CanManage(userID) {
		return errors.New("resource ownership required")
	}
	return nil
}
