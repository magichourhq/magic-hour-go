package types

// Defaults to `gemini-omni-1.2` with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is `ltx-2.5`.
//
// * `gemini-omni-1.2`: Best for precise clips up to 15s, references, and high-resolution output. Requires Creator-level model access or higher.
// * `wan-3.0`: High-quality video with native audio, long clips, and end-frame control. Requires Creator-level model access or higher.
// * `happywan`: Clips up to 45 seconds with native audio and end-frame control. Requires Creator-level model access or higher.
// * `ltx-2.5`: Fastest for general scenes, long clips, audio, and rapid iteration.
// * `kling-4.0`: Create cinematic videos with image and video references and optional audio. Requires Creator-level model access or higher.
type V1AiVideoEditorCreateBodyModelEnum string

const (
	V1AiVideoEditorCreateBodyModelEnumGeminiOmni   V1AiVideoEditorCreateBodyModelEnum = "gemini-omni"
	V1AiVideoEditorCreateBodyModelEnumGeminiOmni11 V1AiVideoEditorCreateBodyModelEnum = "gemini-omni-1.1"
	V1AiVideoEditorCreateBodyModelEnumGeminiOmni12 V1AiVideoEditorCreateBodyModelEnum = "gemini-omni-1.2"
	V1AiVideoEditorCreateBodyModelEnumHappywan     V1AiVideoEditorCreateBodyModelEnum = "happywan"
	V1AiVideoEditorCreateBodyModelEnumKling40      V1AiVideoEditorCreateBodyModelEnum = "kling-4.0"
	V1AiVideoEditorCreateBodyModelEnumLtx23        V1AiVideoEditorCreateBodyModelEnum = "ltx-2.3"
	V1AiVideoEditorCreateBodyModelEnumLtx25        V1AiVideoEditorCreateBodyModelEnum = "ltx-2.5"
	V1AiVideoEditorCreateBodyModelEnumWan30        V1AiVideoEditorCreateBodyModelEnum = "wan-3.0"
)
