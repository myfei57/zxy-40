package media

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Media is one uploaded inspection image with its rotation tag and checksum.
type Media struct {
	ID          string    `json:"id"`
	TaskID      string    `json:"task_id"`
	TowerID     string    `json:"tower_id"`
	RotationTag string    `json:"rotation_tag"`
	Path        string    `json:"path"`
	Checksum    string    `json:"checksum"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	UploadedAt  time.Time `json:"uploaded_at"`
	Verified    bool      `json:"verified"`
}

var (
	ErrNotFound      = errors.New("media not found")
	ErrEmptyImage    = errors.New("image payload is empty")
	ErrInvalidSize   = errors.New("image dimensions are invalid")
	ErrQuotaExceeded = errors.New("image quota exceeded")
)

// New builds a media record with a fresh identifier.
func New(taskID, towerID, rotationTag, checksum, path string, width, height int) Media {
	return Media{
		ID:          uuid.NewString(),
		TaskID:      taskID,
		TowerID:     towerID,
		RotationTag: rotationTag,
		Path:        path,
		Checksum:    checksum,
		Width:       width,
		Height:      height,
		UploadedAt:  time.Now().UTC(),
	}
}

// MarkVerified marks the media as quality-verified.
func (m *Media) MarkVerified() { m.Verified = true }

// Checksum returns the sha256 hex digest of image payload bytes.
func Checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
