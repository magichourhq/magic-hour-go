package types

// Provide the assets for voice cloning.
type V1AiVoiceClonerCreateBodyAssets struct {
	// The audio used to clone the voice. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files).
	//
	// - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters.
	// - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.
	AudioFilePath string `json:"audio_file_path"`
}
