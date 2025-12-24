package crypto

import "crypto/elliptic"

// GetCurve returns the elliptic curve used for cryptographic operations
func GetCurve() elliptic.Curve {
	return curve
}

// IsValidPoint checks if a point is on the curve
func IsValidPoint(p Point) bool {
	return curve.IsOnCurve(p.X, p.Y)
}
