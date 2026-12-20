package types

// Requires a paid account. `720p` and `1080p` set the shorter side of the output. `2k` and `4k` set the longer side. The aspect ratio stays the same.
type V1AiVideoUpscalerCreateBodyResolutionEnum string

const (
	V1AiVideoUpscalerCreateBodyResolutionEnum1080p V1AiVideoUpscalerCreateBodyResolutionEnum = "1080p"
	V1AiVideoUpscalerCreateBodyResolutionEnum2k    V1AiVideoUpscalerCreateBodyResolutionEnum = "2k"
	V1AiVideoUpscalerCreateBodyResolutionEnum4k    V1AiVideoUpscalerCreateBodyResolutionEnum = "4k"
	V1AiVideoUpscalerCreateBodyResolutionEnum720p  V1AiVideoUpscalerCreateBodyResolutionEnum = "720p"
)
