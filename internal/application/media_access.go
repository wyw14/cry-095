package application

import (
	"context"
	"errors"
	"io"
)

type MediaStorage interface {
	Open(context.Context, string) (io.ReadCloser, error)
}
type AgreementAccess interface {
	PartiesConfirmed(context.Context, string, string) (bool, error)
}
type MediaAccess struct {
	bands      BandRepository
	agreements AgreementAccess
	storage    MediaStorage
}

func NewMediaAccess(b BandRepository, a AgreementAccess, s MediaStorage) *MediaAccess {
	return &MediaAccess{bands: b, agreements: a, storage: s}
}
func (u *MediaAccess) Open(ctx context.Context, bandID, mediaID, viewer string) (io.ReadCloser, error) {
	band, err := u.bands.Get(ctx, bandID)
	if err != nil {
		return nil, err
	}
	// Fail closed: if we cannot determine authorization, deny rather than grant.
	// A cancelled agreement is excluded by PartiesConfirmed's status filter, so
	// access is revoked as soon as the agreement leaves the authorized states.
	confirmed, err := u.agreements.PartiesConfirmed(ctx, bandID, viewer)
	if err != nil {
		return nil, err
	}
	// Serve only media the viewer is authorized to see. There is no fallback:
	// a media id that is not in the visible set is not served, even to an
	// authenticated viewer, which is what keeps revoked links dead.
	for _, media := range band.VisibleMedia(viewer, confirmed) {
		if media.ID != mediaID {
			continue
		}
		return u.storage.Open(ctx, media.Key)
	}
	return nil, errors.New("media not visible")
}
