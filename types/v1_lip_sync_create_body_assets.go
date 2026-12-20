package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Provide the assets for lip-sync. For video, The `video_source` field determines whether `video_file_path` or `youtube_url` field is used
type V1LipSyncCreateBodyAssets struct {
	// The path of the audio file. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	AudioFilePath string `json:"audio_file_path"`
	// Your video file. Required if `video_source` is `file`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	VideoFilePath nullable.Nullable[string] `json:"video_file_path,omitempty"`
	// Choose your video source.
	VideoSource V1LipSyncCreateBodyAssetsVideoSourceEnum `json:"video_source"`
	// YouTube URL (required if `video_source` is `youtube`).
	YoutubeUrl nullable.Nullable[string] `json:"youtube_url,omitempty"`
}
