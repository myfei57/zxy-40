package tower

import "math"

const earthRadiusMeters = 6371000.0

// Distance returns the great-circle distance between two towers in meters.
func Distance(a, b Tower) float64 {
	lat1 := a.Lat * math.Pi / 180
	lat2 := b.Lat * math.Pi / 180
	dlat := (b.Lat - a.Lat) * math.Pi / 180
	dlng := (b.Lng - a.Lng) * math.Pi / 180
	sinLat := math.Sin(dlat / 2)
	sinLng := math.Sin(dlng / 2)
	hav := sinLat*sinLat + math.Cos(lat1)*math.Cos(lat2)*sinLng*sinLng
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(hav))
}

// Offset shifts a coordinate by a small east/north offset in meters.
func Offset(lat, lng float64, east, north float64) (float64, float64) {
	dlat := north / earthRadiusMeters
	dlng := east / (earthRadiusMeters * math.Cos(lat*math.Pi/180))
	return lat + dlat*180/math.Pi, lng + dlng*180/math.Pi
}
