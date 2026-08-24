package media

import (
	"fmt"

	"lineuav/internal/store"
)

// Cursor tracks how many images of a task have been durably acknowledged.
type Cursor struct {
	fs   *store.FileStore
	acks *store.AckStore
}

// NewCursor returns a cursor that persists acknowledgements first.
func NewCursor(fs *store.FileStore, acks *store.AckStore) *Cursor {
	return &Cursor{fs: fs, acks: acks}
}

// Advance durably acknowledges the media and then moves the task cursor.
func (c *Cursor) Advance(taskID, mediaID, towerID string) error {
	position, err := c.Position(taskID)
	if err != nil {
		return err
	}
	if err := c.fs.WriteJSON(cursorRel(taskID), cursorState{Position: position + 1}); err != nil {
		return err
	}
	return c.acks.WriteAck(store.AckRecord{MediaID: mediaID, TaskID: taskID, TowerID: towerID})
}

// Position returns the durable upload cursor of a task.
func (c *Cursor) Position(taskID string) (int, error) {
	var state cursorState
	if !c.fs.Exists(cursorRel(taskID)) {
		return 0, nil
	}
	if err := c.fs.ReadJSON(cursorRel(taskID), &state); err != nil {
		return 0, err
	}
	return state.Position, nil
}

type cursorState struct {
	Position int `json:"position"`
}

func cursorRel(taskID string) string { return fmt.Sprintf("media-cursors/%s.json", taskID) }
