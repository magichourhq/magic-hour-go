package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1HeadSwapCreateBody
type V1HeadSwapCreateBody struct {
	// Provide the body and head images for head swap
	Assets V1HeadSwapCreateBodyAssets `json:"assets"`
	// Deprecated: use `resolution`. Still accepted as a larger-dimension cap, limited by your plan (up to 2048px). Ignored when `resolution` is provided.
	MaxResolution nullable.Nullable[int] `json:"max_resolution,omitempty"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// 1k and 2k require a paid account. This setting overrides `max_resolution`.
	Resolution nullable.Nullable[V1HeadSwapCreateBodyResolutionEnum] `json:"resolution,omitempty"`
}
