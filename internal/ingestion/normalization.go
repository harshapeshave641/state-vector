package ingestion

import (
	"wsv/internal/models"
)

// Normalize applies the scale factor and offset to the raw value.
// Formula: normalized = (raw * scale_factor) + offset_value
func Normalize(rawValue float64, signal *models.Signal) float64 {
	// For now, we only have basic linear normalization as per the plan.
	// We can expand this based on signal.NormalizerType if needed.
	return (rawValue * signal.ScaleFactor) + signal.OffsetValue
}
