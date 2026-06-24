package valueobject

import "math"


func isAreaSimilar(a, b *float64, percentThreshold, minAbs, maxAbs float64) bool {
	if a == nil || b == nil {
		return true
	}

	diff := math.Abs(*a - *b)
	maxArea := math.Max(*a, *b)

	allowedError := maxArea * percentThreshold

	if allowedError < minAbs {
		allowedError = minAbs
	}
	if allowedError > maxAbs {
		allowedError = maxAbs
	}

	return diff <= allowedError
}

type CategoryAttributes interface {
	IsStrictMatchWith(other CategoryAttributes) bool
}
