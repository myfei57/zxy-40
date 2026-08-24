package audit

import "time"

// List returns audit events, optionally filtered by kind.
func (s *Store) List(kind string) ([]Event, error) {
	rows, err := s.journal.Read("audit")
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, row := range rows {
		e := Event{}
		if id, ok := row["id"].(string); ok {
			e.ID = id
		}
		if taskID, ok := row["task_id"].(string); ok {
			e.TaskID = taskID
		}
		if k, ok := row["kind"].(string); ok {
			e.Kind = k
		}
		if detail, ok := row["detail"].(string); ok {
			e.Detail = detail
		}
		if at, ok := row["at"].(string); ok {
			if parsed, err := time.Parse(time.RFC3339Nano, at); err == nil {
				e.At = parsed
			}
		}
		if kind != "" && e.Kind != kind {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

// Recent returns the newest n audit events.
func (s *Store) Recent(n int) ([]Event, error) {
	events, err := s.List("")
	if err != nil {
		return nil, err
	}
	if n < 0 || n > len(events) {
		n = len(events)
	}
	recent := make([]Event, 0, n)
	for i := len(events) - 1; i >= 0 && len(recent) < n; i-- {
		recent = append(recent, events[i])
	}
	return recent, nil
}
