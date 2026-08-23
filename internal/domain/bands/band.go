package bands

import (
	"errors"
	"github.com/wyw14/cry-095/internal/domain/shared"
	"sort"
	"time"
)

type Member struct {
	UserID, Instrument string
	JoinedAt           time.Time
	Active             bool
}
type Band struct {
	ID, Name, Bio string
	OwnerID       string
	Members       map[string]Member
	Genres        []string
	Media         []Media
	Availability  []shared.TimeRange
	Version       int64
}
type Media struct {
	ID, Title, Key, MIME string
	Visibility           Visibility
	AddedBy              string
	AddedAt              time.Time
}
type Visibility string

const (
	Public      Visibility = "public"
	MembersOnly Visibility = "members"
	Negotiation Visibility = "negotiation"
)

func NewBand(id, name, owner string, now time.Time) (Band, error) {
	if id == "" || name == "" || owner == "" {
		return Band{}, errors.New("invalid band")
	}
	return Band{ID: id, Name: name, OwnerID: owner, Members: map[string]Member{owner: {UserID: owner, JoinedAt: now.UTC(), Active: true}}, Version: 1}, nil
}
func (b *Band) AddMember(actor string, member Member) error {
	if actor != b.OwnerID {
		return errors.New("only owner can add members")
	}
	if member.UserID == "" {
		return errors.New("member id required")
	}
	member.Active = true
	b.Members[member.UserID] = member
	b.Version++
	return nil
}
func (b *Band) AddMedia(actor string, m Media) error {
	if _, ok := b.Members[actor]; !ok {
		return errors.New("member required")
	}
	if m.ID == "" || m.Key == "" {
		return errors.New("media metadata required")
	}
	m.AddedBy = actor
	b.Media = append(b.Media, m)
	b.Version++
	return nil
}
func (b Band) VisibleMedia(viewer string, confirmed bool) []Media {
	member := viewer == b.OwnerID
	if !member {
		_, member = b.Members[viewer]
	}
	visible := make([]Media, 0, len(b.Media))
	for _, media := range b.Media {
		switch media.Visibility {
		case Public:
			visible = append(visible, media)
		case MembersOnly:
			if member {
				visible = append(visible, media)
			}
		case Negotiation:
			// Negotiation media is shared explicitly per confirmed agreement. It
			// unlocks only when there is an active authorization with the viewer
			// (confirmed) — never merely because some agreement exists, and never
			// to other members who are not party to the deal.
			if confirmed {
				visible = append(visible, media)
			}
		}
	}
	sort.Slice(visible, func(i, j int) bool {
		return visible[i].AddedAt.Before(visible[j].AddedAt)
	})
	return visible
}
func (b *Band) AddAvailability(actor string, r shared.TimeRange) error {
	if _, ok := b.Members[actor]; !ok {
		return errors.New("member required")
	}
	for _, existing := range b.Availability {
		if existing.Overlaps(r) {
			return errors.New("availability overlaps")
		}
	}
	b.Availability = append(b.Availability, r)
	b.Version++
	return nil
}
