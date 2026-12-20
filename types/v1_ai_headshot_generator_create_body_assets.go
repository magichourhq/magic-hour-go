package types

// Provide the assets for headshot photo
type V1AiHeadshotGeneratorCreateBodyAssets struct {
	// The image used to generate the headshot. This image must contain one detectable face. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	ImageFilePath string `json:"image_file_path"`
}
