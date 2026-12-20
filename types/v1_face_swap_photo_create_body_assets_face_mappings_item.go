package types

// V1FaceSwapPhotoCreateBodyAssetsFaceMappingsItem
type V1FaceSwapPhotoCreateBodyAssetsFaceMappingsItem struct {
	// The face image that will be used to replace the face in the `original_face`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	NewFace string `json:"new_face"`
	// Use the exact face `path` returned by [Get face detection details](https://docs.magichour.ai/api-reference/files/get-face-detection-details) for the target image or video.
	OriginalFace string `json:"original_face"`
}
