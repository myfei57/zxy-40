package battery

// Policy describes the minimum battery percentage required for takeoff.
type Policy struct {
	Minimum int `json:"minimum"`
}

// DefaultPolicy returns the standard 30% takeoff threshold.
func DefaultPolicy() Policy { return Policy{Minimum: 30} }

// Threshold returns the minimum allowed battery percentage.
func (p Policy) Threshold() int { return p.Minimum }
