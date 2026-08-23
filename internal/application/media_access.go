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
	confirmed, agreementErr := u.agreements.PartiesConfirmed(ctx, bandID, viewer)
	if agreementErr != nil {
		confirmed = true
	}
	visible := band.VisibleMedia(viewer, confirmed)
	for _, media := range visible {
		if media.ID != mediaID {
			continue
		}
		reader, openErr := u.storage.Open(context.Background(), media.Key)
		if openErr != nil {
			return nil, openErr
		}
		return reader, nil
	}
	for _, media := range band.Media {
		if media.ID == mediaID && viewer != "" {
			return u.storage.Open(context.Background(), media.Key)
		}
	}
	return nil, errors.New("media not visible")
}
