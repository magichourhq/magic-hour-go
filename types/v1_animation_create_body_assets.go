package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Provide the assets for animation.
type V1AnimationCreateBodyAssets struct {
	// The path of the input audio. This field is required if `audio_source` is `file`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	AudioFilePath nullable.Nullable[string] `json:"audio_file_path,omitempty"`
	// Optionally add an audio source if you'd like to incorporate audio into your video
	AudioSource V1AnimationCreateBodyAssetsAudioSourceEnum `json:"audio_source"`
	// An initial image to use a the first frame of the video. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	ImageFilePath nullable.Nullable[string] `json:"image_file_path,omitempty"`
	// Using a youtube video as the input source. This field is required if `audio_source` is `youtube`
	YoutubeUrl nullable.Nullable[string] `json:"youtube_url,omitempty"`
}
