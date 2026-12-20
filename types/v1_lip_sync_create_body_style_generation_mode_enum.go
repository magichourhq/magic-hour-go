package types

// Choose a lip sync mode. Pricing is per started second at the selected resolution.
// * `lite` - Fast lip sync - best for simple videos.
// * `standard` - Natural, accurate lip sync - best for most creators. Requires visible mouth movement in the opening seconds of the input video.
// * `pro` - Premium fidelity with enhanced detail - best for professionals. Requires visible mouth movement in the opening seconds of the input video. Requires a paid account and costs twice the standard rate.
//
// If your source is a still image, including a still image saved as a static video, use [AI Talking Photo](https://docs.magichour.ai/api-reference/video-projects/ai-talking-photo) with the original image and your audio instead.
type V1LipSyncCreateBodyStyleGenerationModeEnum string

const (
	V1LipSyncCreateBodyStyleGenerationModeEnumLite     V1LipSyncCreateBodyStyleGenerationModeEnum = "lite"
	V1LipSyncCreateBodyStyleGenerationModeEnumPro      V1LipSyncCreateBodyStyleGenerationModeEnum = "pro"
	V1LipSyncCreateBodyStyleGenerationModeEnumStandard V1LipSyncCreateBodyStyleGenerationModeEnum = "standard"
)
