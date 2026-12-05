package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1BodySwapCreateBody
type V1BodySwapCreateBody struct {
	// Person image and scene image for body swap
	Assets V1BodySwapCreateBodyAssets `json:"assets"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// Output resolution. On Free, use 640px. Resolution determines the credits charged.
	Resolution V1BodySwapCreateBodyResolutionEnum `json:"resolution"`
}
