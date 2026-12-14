package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1VideoImportCreateBody
type V1VideoImportCreateBody struct {
	Assets V1VideoImportCreateBodyAssets `json:"assets"`
	// End time of your clip (seconds). Must be greater than start_seconds.
	EndSeconds float64 `json:"end_seconds"`
	// Give your video a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
}
