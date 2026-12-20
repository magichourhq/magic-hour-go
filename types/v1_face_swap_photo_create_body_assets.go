package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Provide the assets for face swap photo
type V1FaceSwapPhotoCreateBodyAssets struct {
	// This is the array of face mappings used for multiple face swap. The value is required if `face_swap_mode` is `individual-faces`.
	FaceMappings nullable.Nullable[[]V1FaceSwapPhotoCreateBodyAssetsFaceMappingsItem] `json:"face_mappings,omitempty"`
	// Choose how to swap faces:
	// - **all-faces** (recommended) — swap all detected faces using one replacement image
	// - **individual-faces** — specify exact mappings using `face_mappings`
	FaceSwapMode nullable.Nullable[V1FaceSwapPhotoCreateBodyAssetsFaceSwapModeEnum] `json:"face_swap_mode,omitempty"`
	// This is the image from which the face is extracted. The value is required if `face_swap_mode` is `all-faces`.
	//
	// Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	SourceFilePath nullable.Nullable[string] `json:"source_file_path,omitempty"`
	// This is the image where the face from the source image will be placed. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	TargetFilePath string `json:"target_file_path"`
}
