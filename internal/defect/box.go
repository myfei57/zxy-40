package defect

import "lineuav/internal/media"

// MapBox converts a normalized detector box into pixel coordinates inside the
// image region, so the marked area matches the inspected component.
func MapBox(nx, ny, nw, nh float64, region media.Region) Box {
	x1, y1 := region.Resolve(nx, ny)
	x2, y2 := region.Resolve(nx+nw, ny+nh)
	return Box{Left: x1 + region.OffsetX, Top: y1 + region.OffsetY, Right: x2 + region.OffsetX, Bottom: y2 + region.OffsetY}
}

// Valid reports whether the box is well-formed.
func (b Box) Valid() bool {
	return b.Left >= 0 && b.Top >= 0 && b.Right > b.Left && b.Bottom > b.Top
}
