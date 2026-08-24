package media

import "lineuav/internal/store"

// AckService re-confirms uploads and reports durable acknowledgement state.
type AckService struct {
	acks *store.AckStore
}

// NewAckService returns an acknowledgement service bound to the ack store.
func NewAckService(acks *store.AckStore) *AckService { return &AckService{acks: acks} }

// Confirm re-persists the acknowledgement for a media record.
func (a *AckService) Confirm(mediaID string) (store.AckRecord, bool, error) {
	rec, ok, err := a.acks.Get(mediaID)
	if err != nil {
		return store.AckRecord{}, false, err
	}
	if !ok {
		return store.AckRecord{}, false, nil
	}
	if err := a.acks.WriteAck(rec); err != nil {
		return store.AckRecord{}, false, err
	}
	return rec, true, nil
}

// Durable reports whether the media acknowledgement has been persisted.
func (a *AckService) Durable(mediaID string) bool { return a.acks.HasAck(mediaID) }
