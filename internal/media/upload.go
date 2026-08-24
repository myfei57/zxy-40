package media

import (
	"fmt"

	"lineuav/internal/quota"
	"lineuav/internal/store"
)

// Uploader ingests an inspection image and makes it durably acknowledged.
type Uploader struct {
	media    *Store
	fs       *store.FileStore
	quota    *quota.Service
	rotation *Rotation
	cursor   *Cursor
}

// NewUploader wires the uploader to storage, quota, rotation and cursor.
func NewUploader(media *Store, fs *store.FileStore, quota *quota.Service, rotation *Rotation, cursor *Cursor) *Uploader {
	return &Uploader{media: media, fs: fs, quota: quota, rotation: rotation, cursor: cursor}
}

// Upload stores the image, acknowledges it durably and advances the task cursor.
func (u *Uploader) Upload(taskID, lineID, towerID string, image []byte, width, height int) (Media, error) {
	if len(image) == 0 {
		return Media{}, ErrEmptyImage
	}
	if width <= 0 || height <= 0 {
		return Media{}, ErrInvalidSize
	}
	allowed, err := u.quota.Check(taskID)
	if err != nil {
		return Media{}, err
	}
	if !allowed {
		return Media{}, ErrQuotaExceeded
	}
	tag, err := u.rotation.TagFor(lineID, towerID)
	if err != nil {
		return Media{}, err
	}
	sum := Checksum(image)
	rec := New(taskID, towerID, tag, sum, "", width, height)
	path := fmt.Sprintf("media-files/%s.bin", rec.ID)
	if err := u.fs.WriteBytes(path, image); err != nil {
		return Media{}, err
	}
	rec.Path = path
	if err := u.media.Save(rec); err != nil {
		return Media{}, err
	}
	if err := u.cursor.Advance(taskID, rec.ID, towerID); err != nil {
		return Media{}, err
	}
	if _, err := u.quota.Reserve(taskID); err != nil {
		return Media{}, err
	}
	return rec, nil
}
