package types

// Provide the assets for face detection
type V1FaceDetectionCreateBodyAssets struct {
	// This is the image or video where the face will be detected. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	TargetFilePath string `json:"target_file_path"`
}
