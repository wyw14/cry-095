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
	confirmed, err := u.agreements.PartiesConfirmed(ctx, bandID, viewer)
	if err != nil {
		return nil, err
	}
	for _, media := range band.VisibleMedia(viewer, confirmed) {
		if media.ID == mediaID {
			return u.storage.Open(ctx, media.Key)
		}
	}
	return nil, errors.New("media not visible")
}
