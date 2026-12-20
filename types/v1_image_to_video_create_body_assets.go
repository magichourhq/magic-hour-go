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
	// Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	EndImageFilePath nullable.Nullable[string] `json:"end_image_file_path,omitempty"`
	// The path of the image file. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	ImageFilePath string `json:"image_file_path"`
}
