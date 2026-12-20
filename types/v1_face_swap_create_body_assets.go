package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Provide the assets for face swap. For video, The `video_source` field determines whether `video_file_path` or `youtube_url` field is used
type V1FaceSwapCreateBodyAssets struct {
	// This is the array of face mappings used for multiple face swap. The value is required if `face_swap_mode` is `individual-faces`.
	FaceMappings nullable.Nullable[[]V1FaceSwapCreateBodyAssetsFaceMappingsItem] `json:"face_mappings,omitempty"`
	// Choose how to swap faces:
	// - **all-faces** (recommended) — swap all detected faces using one replacement image
	// - **individual-faces** — specify exact mappings using `face_mappings`
	FaceSwapMode nullable.Nullable[V1FaceSwapCreateBodyAssetsFaceSwapModeEnum] `json:"face_swap_mode,omitempty"`
	// The path of the input image with the face to be swapped.  The value is required if `face_swap_mode` is `all-faces`.
	//
	// Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	ImageFilePath nullable.Nullable[string] `json:"image_file_path,omitempty"`
	// Your video file. Required if `video_source` is `file`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	VideoFilePath nullable.Nullable[string] `json:"video_file_path,omitempty"`
	// Choose your video source.
	VideoSource V1FaceSwapCreateBodyAssetsVideoSourceEnum `json:"video_source"`
	// YouTube URL (required if `video_source` is `youtube`).
	YoutubeUrl nullable.Nullable[string] `json:"youtube_url,omitempty"`
}
