package venues

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/identity"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"strings"
	"time"
)

type Equipment struct {
	ID, Name string
	Quantity int
	Notes    string
}
type Venue struct {
	ID, Name, AddressTier string
	Capacity              int
	Owner                 identity.ResourceOwner
	Equipment             map[string]Equipment
	Rules                 []string
	Openings              []shared.TimeRange
	Version               int64
}

func NewVenue(id, name, owner string, capacity int) (Venue, error) {
	if id == "" || name == "" || owner == "" || capacity <= 0 {
		return Venue{}, errors.New("invalid venue")
	}
	return Venue{ID: id, Name: name, Capacity: capacity, Owner: identity.ResourceOwner{OwnerID: owner, AdminIDs: map[string]bool{}}, Equipment: map[string]Equipment{}, Version: 1}, nil
}
func (v *Venue) AddAdmin(actor, admin string) error {
	if actor != v.Owner.OwnerID {
		return errors.New("owner required")
	}
	if admin == "" {
		return errors.New("admin required")
	}
	v.Owner.AdminIDs[admin] = true
	v.Version++
	return nil
}
func (v *Venue) AddEquipment(actor string, e Equipment) error {
	if err := identity.RequireManage(v.Owner, actor); err != nil {
		return err
	}
	if e.ID == "" || e.Name == "" || e.Quantity <= 0 {
		return errors.New("invalid equipment")
	}
	v.Equipment[e.ID] = e
	v.Version++
	return nil
}
func (v *Venue) AddOpening(actor string, r shared.TimeRange) error {
	if err := identity.RequireManage(v.Owner, actor); err != nil {
		return err
	}
	for _, existing := range v.Openings {
		if existing.Overlaps(r) {
			return errors.New("opening overlaps")
		}
	}
	v.Openings = append(v.Openings, r)
	v.Version++
	return nil
}
func (v Venue) HasEquipment(name string, quantity int) bool {
	for _, e := range v.Equipment {
		if strings.EqualFold(e.Name, name) && e.Quantity >= quantity {
			return true
		}
	}
	return false
}
func (v Venue) IsOpen(r shared.TimeRange) bool {
	for _, o := range v.Openings {
		if !r.Start.Before(o.Start) && !r.End.After(o.End) {
			return true
		}
	}
	return false
}
func (v *Venue) RetireRule(actor, rule string) error {
	if err := identity.RequireManage(v.Owner, actor); err != nil {
		return err
	}
	for i, item := range v.Rules {
		if item == rule {
			v.Rules = append(v.Rules[:i], v.Rules[i+1:]...)
			v.Version++
			return nil
		}
	}
	return errors.New("rule not found")
}

var _ = time.UTC
