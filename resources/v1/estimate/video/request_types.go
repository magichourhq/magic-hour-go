package video

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// ListRequest
type ListRequest struct {
	// The `end_seconds` of the create request. Used by every tool.
	EndSeconds float64 `json:"end_seconds"`
	// The create endpoint to price, named by its path. For example `image-to-video` for `POST /v1/image-to-video`.
	Tool types.V1EstimateVideoListToolEnum `json:"tool"`
	// The `audio` of the create request. Used by `image-to-video`, `text-to-video`. Defaults to `false`.
	Audio nullable.Nullable[bool] `json:"audio,omitempty"`
	// Whether the create request sends `references`. If any is a video, set `has_video_reference` instead, which implies this and prices the video input. Used by `text-to-video`, where it can change the model that `default` selects. Defaults to `false`.
	HasReferences nullable.Nullable[bool] `json:"has_references,omitempty"`
	// Whether any of the create request's `references` is a video. Used by `text-to-video`. Defaults to `false`.
	HasVideoReference nullable.Nullable[bool] `json:"has_video_reference,omitempty"`
	// The `style.mode` of the create request. Used by `character-replace`. Defaults to `replace`.
	Mode nullable.Nullable[types.V1EstimateVideoListModeEnum] `json:"mode,omitempty"`
	// The `model` of the create request. Used by `image-to-video`, `text-to-video`, `ai-ugc-ad`, `ai-video-editor`, `character-replace`. `image-to-video` and `text-to-video` default to `default`, the model the create request picks for your plan, resolution and duration. For `ai-video-editor`, omit the model or pass `default` to price the plan default. For `character-replace`, omit the model to price `wan-animate`, the create request's default.
	Model nullable.Nullable[string] `json:"model,omitempty"`
	// The `resolution` of the create request. Used by `image-to-video`, `text-to-video`, `ai-ugc-ad`, `ai-video-editor`, `character-replace`, `audio-to-video`, `ai-video-translator`, `ai-video-upscaler`, `face-swap`. `image-to-video`, `text-to-video`, `ai-video-editor` and `character-replace` default to the resolution the create request uses for your model and plan. `ai-video-translator` and `face-swap` default to `480p`.
	Resolution nullable.Nullable[string] `json:"resolution,omitempty"`
	// The `start_seconds` of the create request, for tools whose create request has it. Defaults to 0.
	StartSeconds nullable.Nullable[float64] `json:"start_seconds,omitempty"`
}
