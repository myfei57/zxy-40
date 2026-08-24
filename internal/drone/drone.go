package drone

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Status is the aircraft lifecycle state.
type Status string

const (
	StatusGrounded    Status = "grounded"
	StatusFlying      Status = "flying"
	StatusAborted     Status = "aborted"
	StatusMaintenance Status = "maintenance"
)

// Drone is an inspection aircraft with live battery telemetry.
type Drone struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	BatteryPercent int       `json:"battery_percent"`
	Status         Status    `json:"status"`
	TaskID         string    `json:"task_id"`
	RouteID        string    `json:"route_id"`
	UpdatedAt      time.Time `json:"updated_at"`
}

var (
	ErrNotFound       = errors.New("drone not found")
	ErrInvalidBattery = errors.New("battery percent is out of range")
	ErrLowBattery     = errors.New("battery is too low to launch")
	ErrNotFlying      = errors.New("drone is not flying")
	ErrNotGrounded    = errors.New("drone is not grounded")
)

// NewDrone builds a grounded drone with an initial battery level.
func NewDrone(name string, battery int) Drone {
	return Drone{
		ID:             uuid.NewString(),
		Name:           name,
		BatteryPercent: battery,
		Status:         StatusGrounded,
		UpdatedAt:      time.Now().UTC(),
	}
}

// Valid validates the battery range.
func (d Drone) Valid() error {
	if d.BatteryPercent < 0 || d.BatteryPercent > 100 {
		return ErrInvalidBattery
	}
	return nil
}
