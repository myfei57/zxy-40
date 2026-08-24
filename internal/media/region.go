package media

import "math"

// Region maps normalized image coordinates into pixel space with an inset
// margin, so detection boxes stay inside the usable area of the frame.
type Region struct {
	Width   int `json:"width"`
	Height  int `json:"height"`
	OffsetX int `json:"offset_x"`
	OffsetY int `json:"offset_y"`
}

// DefaultRegion builds the default region for an image.
func DefaultRegion(width, height int) Region {
	return Region{
		Width:   width,
		Height:  height,
		OffsetX: width / 10,
		OffsetY: height / 10,
	}
}

// Resolve converts a normalized coordinate (0..1) into pixel space.
func (r Region) Resolve(nx, ny float64) (int, int) {
	usableW := float64(r.Width - 2*r.OffsetX)
	usableH := float64(r.Height - 2*r.OffsetY)
	x := float64(r.OffsetX) + nx*usableW
	y := float64(r.OffsetY) + ny*usableH
	return int(math.Round(x)), int(math.Round(y))
}
