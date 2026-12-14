package types

// V1VideoImportCreateBodyAssets
type V1VideoImportCreateBodyAssets struct {
	// Poster image shown for the video. The file_path returned by the upload urls API.
	ImageFilePath string `json:"image_file_path"`
	// Video to import. The file_path returned by the upload urls API.
	VideoFilePath string `json:"video_file_path"`
}
