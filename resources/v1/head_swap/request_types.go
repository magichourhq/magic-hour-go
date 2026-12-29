package head_swap

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// CreateRequest
type CreateRequest struct {
	// Provide the body and head images for head swap
	Assets types.V1HeadSwapCreateBodyAssets `json:"assets"`
	// Deprecated: use `resolution`. Still accepted with Qwen Edit as a larger-dimension cap, limited by your plan (up to 2048px). Ignored when `resolution` is provided.
	MaxResolution nullable.Nullable[int] `json:"max_resolution,omitempty"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// Use `640px` or omit all size settings for Qwen Image 2.1. It keeps the body image's shape with a 640px long edge. In group photos it targets the largest detected person, and other people may also change. `1k` and `2k` use Qwen Edit and require a paid account.
	Resolution nullable.Nullable[types.V1HeadSwapCreateBodyResolutionEnum] `json:"resolution,omitempty"`
}
