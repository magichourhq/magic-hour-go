package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Success
type V1EstimateVideoListResponse struct {
	// Credits a create request with these fields charges.
	EstimatedCredits int `json:"estimated_credits"`
	// Model used for `estimated_credits`. Only returned for `image-to-video` and `text-to-video`.
	Model nullable.Nullable[string] `json:"model,omitempty"`
	// Resolution used for `estimated_credits`. Only returned for `image-to-video` and `text-to-video`.
	Resolution nullable.Nullable[string] `json:"resolution,omitempty"`
}
