package media

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"lineuav/internal/store"
)

// Backlog finds towers whose images were captured but never uploaded, and can
// re-transmit them from the local spool.
type Backlog struct {
	media    *Store
	fs       *store.FileStore
	acks     *store.AckStore
	rotation *Rotation
}

// NewBacklog returns a backlog service bound to media, spool and ack storage.
func NewBacklog(media *Store, fs *store.FileStore, acks *store.AckStore, rotation *Rotation) *Backlog {
	return &Backlog{media: media, fs: fs, acks: acks, rotation: rotation}
}

// Pending returns the towers that still lack an uploaded image.
func (b *Backlog) Pending(taskID string, expectedTowers []string) ([]string, error) {
	uploaded, err := b.media.ListByTask(taskID)
	if err != nil {
		return nil, err
	}
	have := make(map[string]bool, len(uploaded))
	for _, m := range uploaded {
		have[m.TowerID] = true
	}
	var missing []string
	for _, towerID := range expectedTowers {
		if !have[towerID] {
			missing = append(missing, towerID)
		}
	}
	return missing, nil
}

// Spool saves a captured image for later transmission.
func (b *Backlog) Spool(taskID, towerID string, image []byte) error {
	return b.fs.WriteBytes(spoolRel(taskID, towerID), image)
}

// Reupload transmits a spooled image for the given tower and re-acknowledges it.
func (b *Backlog) Reupload(taskID, towerID, lineID string, width, height int) (Media, error) {
	data, err := b.fs.ReadBytes(spoolRel(taskID, towerID))
	if err != nil {
		return Media{}, err
	}
	tag, err := b.rotation.TagFor(lineID, towerID)
	if err != nil {
		return Media{}, err
	}
	id := spoolMediaID(taskID, towerID)
	sum := Checksum(data)
	rec := Media{
		ID:          id,
		TaskID:      taskID,
		TowerID:     towerID,
		RotationTag: tag,
		Path:        fmt.Sprintf("media-files/%s.bin", id),
		Checksum:    sum,
		Width:       width,
		Height:      height,
		UploadedAt:  time.Now().UTC(),
	}
	if err := b.fs.WriteBytes(rec.Path, data); err != nil {
		return Media{}, err
	}
	if err := b.media.Save(rec); err != nil {
		return Media{}, err
	}
	if err := b.acks.WriteAck(store.AckRecord{MediaID: id, TaskID: taskID, TowerID: towerID}); err != nil {
		return Media{}, err
	}
	return rec, nil
}

func spoolRel(taskID, towerID string) string {
	return fmt.Sprintf("spool/%s/%s.bin", taskID, towerID)
}

func spoolMediaID(taskID, towerID string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(taskID+"|"+towerID)).String()
}
