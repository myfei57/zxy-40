package quota

import "errors"

// Service enforces per-task image quotas.
type Service struct {
	store *Store
}

// NewService returns a quota service bound to the quota store.
func NewService(store *Store) *Service { return &Service{store: store} }

// Check reports whether another upload is still allowed for the task.
func (s *Service) Check(taskID string) (bool, error) {
	q, err := s.store.Get(taskID)
	if err != nil {
		if errors.Is(err, ErrQuotaNotFound) {
			return false, nil
		}
		return false, err
	}
	return !q.Full(), nil
}

// Remaining returns the number of upload slots left for the task.
func (s *Service) Remaining(taskID string) (int, error) {
	q, err := s.store.Get(taskID)
	if err != nil {
		return 0, err
	}
	remaining := q.Max - q.Used
	if remaining < 0 {
		remaining = 0
	}
	return remaining, nil
}
