package head_swap

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// CreateRequest
type CreateRequest struct {
	// Provide the body and head images for head swap
	Assets types.V1HeadSwapCreateBodyAssets `json:"assets"`
	// Deprecated: use `resolution`. Still accepted as a larger-dimension cap, limited by your plan (up to 2048px). Ignored when `resolution` is provided.
	MaxResolution nullable.Nullable[int] `json:"max_resolution,omitempty"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// 1k and 2k require a paid account. This setting overrides `max_resolution`.
	Resolution nullable.Nullable[types.V1HeadSwapCreateBodyResolutionEnum] `json:"resolution,omitempty"`
}
