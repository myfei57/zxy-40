package quota

import "time"

// Init creates a quota for a task when it first launches.
func (s *Service) Init(taskID string, max int) (Quota, error) {
	if s.store.Exists(taskID) {
		return s.store.Get(taskID)
	}
	q := New(taskID, max)
	if err := s.store.Save(q); err != nil {
		return Quota{}, err
	}
	return q, nil
}

// Reserve consumes one slot after a successful upload.
func (s *Service) Reserve(taskID string) (Quota, error) {
	q, err := s.store.Get(taskID)
	if err != nil {
		return Quota{}, err
	}
	if q.Full() {
		return q, ErrQuotaFull
	}
	q.Used++
	q.UpdatedAt = time.Now().UTC()
	if err := s.store.Save(q); err != nil {
		return Quota{}, err
	}
	return q, nil
}
