package audit

import "lineuav/internal/store"

// Store appends audit events to the durable journal.
type Store struct {
	journal *store.Journal
}

// NewStore returns an audit store bound to the journal.
func NewStore(journal *store.Journal) *Store { return &Store{journal: journal} }

// Record appends one audit event to the journal.
func (s *Store) Record(e Event) error {
	return s.journal.Append("audit", e)
}

// RecordTask appends a task-scoped audit event.
func (s *Store) RecordTask(taskID, kind, detail string) error {
	return s.Record(NewEvent(taskID, kind, detail))
}
