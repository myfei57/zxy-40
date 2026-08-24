package battery

import (
	"fmt"

	"lineuav/internal/drone"
)

// Checker answers the pre-flight battery gate for a drone.
type Checker struct {
	drones  *drone.Store
	policy  Policy
	history *History
}

// NewChecker returns a battery gate bound to live drone telemetry.
func NewChecker(drones *drone.Store, policy Policy, history *History) *Checker {
	return &Checker{drones: drones, policy: policy, history: history}
}

// Allow implements drone.BatteryGate using the live battery telemetry.
func (c *Checker) Allow(droneID string) (bool, string, error) {
	d, err := c.drones.Get(droneID)
	if err != nil {
		return false, "", err
	}
	percent := d.BatteryPercent
	allowed := percent >= c.policy.Threshold()
	reason := fmt.Sprintf("battery %d%%", percent)
	if !allowed {
		reason = fmt.Sprintf("battery %d%% below minimum %d%%", percent, c.policy.Threshold())
	}
	if err := c.history.Record(droneID, percent, allowed); err != nil {
		return false, "", err
	}
	return allowed, reason, nil
}
