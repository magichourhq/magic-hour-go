package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Provide the assets for image-to-video.
type V1ImageToVideoCreateBodyAssets struct {
	// The image to use as the last frame of the video.
	//
	// * **`gemini-omni-1.2`**: Supports 360p, 720p, 1080p, 4k. Requires a duration of 10 seconds or less.
	// * **`happywan`**: Supports 480p, 720p, 1080p.
	// * **`kling-2.6`**: Supports 1080p.
	// * **`kling-3.0`**: Supports 720p, 1080p, 4k.
	// * **`kling-4.0`**: Supports 720p, 1080p.
	// * **`kling-4.5-preview`**: Supports 480p, 1080p.
	// * **`ltx-2.5`**: Supports 480p, 720p, 1080p.
	// * **`minimax-h3`**: Supports 480p, 720p, 1080p.
	// * **`seedance-1.5`**: Supports 480p, 720p, 1080p.
	// * **`seedance-2.0`**: Supports 480p, 720p, 1080p, 4k.
	// * **`seedance-2.0-fast`**: Supports 480p, 720p.
	// * **`seedance-2.0-mini`**: Not supported
	// * **`seedance-2.5`**: Supports 480p, 720p, 1080p, 4k.
	// * **`veo3.1`**: Supports 720p, 1080p. Requires a duration of 8 seconds or less.
	// * **`veo3.1-lite`**: Supports 720p, 1080p. Requires a duration of 8 seconds or less.
	// * **`wan-2.2`**: Not supported
	// * **`wan-3.0`**: Supports 480p, 720p, 1080p.
	//
	// This value is either
	// - a direct URL to the file. The URL path must end in a supported file extension.
	// - `file_path` field from the response of the [upload urls API](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls).
	//
	// See the [file upload guide](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls#input-file) for details.
	//
	EndImageFilePath nullable.Nullable[string] `json:"end_image_file_path,omitempty"`
	// The path of the image file. This value is either
	// - a direct URL to the file. The URL path must end in a supported file extension.
	// - `file_path` field from the response of the [upload urls API](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls).
	//
	// See the [file upload guide](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls#input-file) for details.
	//
	ImageFilePath string `json:"image_file_path"`
}
