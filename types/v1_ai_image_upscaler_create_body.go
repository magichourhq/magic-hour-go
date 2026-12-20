package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1AiImageUpscalerCreateBody
type V1AiImageUpscalerCreateBody struct {
	// Provide the assets for upscaling
	Assets V1AiImageUpscalerCreateBodyAssets `json:"assets"`
	// Give your image a custom name for easy identification.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// Set the scale factor to 2 or 4. On Free, use 2 unless you've bought a qualifying credit pack or completed an Auto Reload. Either purchase unlocks 4x upscaling. Creator, Pro, and Business support both scale factors.
	ScaleFactor float64 `json:"scale_factor"`
	// Style settings for the upscale. Use `mode` (`"preserve"`, `"balanced"`, or `"creative"`). Defaults to `"balanced"`.
	Style nullable.Nullable[V1AiImageUpscalerCreateBodyStyle] `json:"style,omitempty"`
}
