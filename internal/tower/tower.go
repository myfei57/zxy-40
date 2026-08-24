package tower

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	// StatusNormal marks a tower available for inspection.
	StatusNormal = "normal"
	// StatusMaintenance marks a tower under maintenance.
	StatusMaintenance = "maintenance"
)

// Tower is a transmission tower with coordinates, height and inspection state.
type Tower struct {
	ID        string    `json:"id"`
	LineID    string    `json:"line_id"`
	Name      string    `json:"name"`
	Lat       float64   `json:"lat"`
	Lng       float64   `json:"lng"`
	Height    float64   `json:"height"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrNotFound      = errors.New("tower not found")
	ErrInvalidCoords = errors.New("tower coordinates are invalid")
	ErrInvalidHeight = errors.New("tower height is out of range")
	ErrNoLine        = errors.New("tower has no line")
)

// NewTower builds a tower record with a fresh identifier.
func NewTower(lineID, name string, lat, lng, height float64) Tower {
	return Tower{
		ID:        uuid.NewString(),
		LineID:    lineID,
		Name:      name,
		Lat:       lat,
		Lng:       lng,
		Height:    height,
		Status:    StatusNormal,
		UpdatedAt: time.Now().UTC(),
	}
}

// Valid validates coordinates, height and line binding.
func (t Tower) Valid() error {
	if t.LineID == "" {
		return ErrNoLine
	}
	if t.Lat < -90 || t.Lat > 90 || t.Lng < -180 || t.Lng > 180 {
		return fmt.Errorf("%w: lat=%v lng=%v", ErrInvalidCoords, t.Lat, t.Lng)
	}
	if t.Height < 5 || t.Height > 200 {
		return fmt.Errorf("%w: height=%v", ErrInvalidHeight, t.Height)
	}
	return nil
}
