package body_swap

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// CreateRequest
type CreateRequest struct {
	// Person image and scene image for body swap
	Assets types.V1BodySwapCreateBodyAssets `json:"assets"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// Output resolution. On Free, use 640px. Resolution determines the credits charged.
	Resolution types.V1BodySwapCreateBodyResolutionEnum `json:"resolution"`
}
