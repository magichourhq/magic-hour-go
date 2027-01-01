package types

// The aspect ratio of the output image(s). If not specified, defaults to `auto`. Ignored for `flux-2-klein`, `krea-2`, `mai-image-2.7`, and `mai-image-2.7-flash` when an input image is provided; the output keeps the source image's aspect ratio.
type V1AiImageEditorCreateBodyAspectRatioEnum string

const (
	V1AiImageEditorCreateBodyAspectRatioEnum169  V1AiImageEditorCreateBodyAspectRatioEnum = "16:9"
	V1AiImageEditorCreateBodyAspectRatioEnum11   V1AiImageEditorCreateBodyAspectRatioEnum = "1:1"
	V1AiImageEditorCreateBodyAspectRatioEnum23   V1AiImageEditorCreateBodyAspectRatioEnum = "2:3"
	V1AiImageEditorCreateBodyAspectRatioEnum32   V1AiImageEditorCreateBodyAspectRatioEnum = "3:2"
	V1AiImageEditorCreateBodyAspectRatioEnum43   V1AiImageEditorCreateBodyAspectRatioEnum = "4:3"
	V1AiImageEditorCreateBodyAspectRatioEnum45   V1AiImageEditorCreateBodyAspectRatioEnum = "4:5"
	V1AiImageEditorCreateBodyAspectRatioEnum916  V1AiImageEditorCreateBodyAspectRatioEnum = "9:16"
	V1AiImageEditorCreateBodyAspectRatioEnumAuto V1AiImageEditorCreateBodyAspectRatioEnum = "auto"
)
