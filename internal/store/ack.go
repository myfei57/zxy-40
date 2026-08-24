package store

import (
	"fmt"
	"time"
)

// AckRecord marks one uploaded media file as durably acknowledged.
type AckRecord struct {
	MediaID string    `json:"media_id"`
	TaskID  string    `json:"task_id"`
	TowerID string    `json:"tower_id"`
	AckedAt time.Time `json:"acked_at"`
}

// AckStore persists acknowledgements as individual JSON files.
type AckStore struct {
	fs      *FileStore
	pending map[string]AckRecord
}

// NewAckStore returns an AckStore bound to the given file store.
func NewAckStore(fs *FileStore) *AckStore {
	return &AckStore{fs: fs, pending: make(map[string]AckRecord)}
}

// WriteAck buffers the acknowledgement; it is not durable until flushed.
func (a *AckStore) WriteAck(rec AckRecord) error {
	if rec.MediaID == "" {
		return fmt.Errorf("ack media id is empty")
	}
	rec.AckedAt = time.Now()
	a.pending[rec.MediaID] = rec
	return nil
}

// HasAck reports whether the acknowledgement file is present on disk.
func (a *AckStore) HasAck(mediaID string) bool {
	return a.fs.Exists(ackRel(mediaID))
}

// Get loads the acknowledgement for a media record.
func (a *AckStore) Get(mediaID string) (AckRecord, bool, error) {
	var rec AckRecord
	if !a.HasAck(mediaID) {
		return AckRecord{}, false, nil
	}
	if err := a.fs.ReadJSON(ackRel(mediaID), &rec); err != nil {
		return AckRecord{}, false, err
	}
	return rec, true, nil
}

func ackRel(mediaID string) string {
	return fmt.Sprintf("acks/%s.json", mediaID)
}
