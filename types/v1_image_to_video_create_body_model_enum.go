package types

// The AI model to use for video generation.
//
// * `default`: selects a model based on your account's model access, resolution, and duration. A qualifying credit pack purchase or a successful Auto Reload gives a Free account Creator-level model access.
// * `gemini-omni-1.2`: Best for precise clips up to 15s, references, and high-resolution output.
// * `happywan`: Clips up to 45 seconds with native audio and end-frame control.
// * `kling-2.6`: Best for action, motion blur, and controlled camera moves.
// * `kling-3.0`: Best for cinematic stories, references, and optional audio.
// * `kling-4.0`: Create cinematic videos with image and video references and optional audio.
// * `kling-4.5-preview`: Create videos up to 45 seconds with native dialogue, music, and sound effects.
// * `ltx-2.5`: Fastest for general scenes, long clips, audio, and rapid iteration.
// * `minimax-h3`: Great for reference-driven clips with native audio and longer durations.
// * `seedance-1.5`: Best for smooth, consistent motion with an end frame.
// * `seedance-2.0`: Best for reference-led clips with precise subject control.
// * `seedance-2.0-fast`: Fast reference-led clips with consistent motion and audio.
// * `seedance-2.0-mini`: Faster reference-led clips with consistent motion and audio.
// * `seedance-2.5`: Best for premium realism, detail, and natural motion.
// * `veo3.1`: Best for romantic interactions and expressive action, with realistic detail.
// * `veo3.1-lite`: Balanced realism and audio at a lower cost than Veo 3.1.
// * `wan-2.2`: Best for physical motion, action, and camera movement.
// * `wan-3.0`: High-quality video with native audio, long clips, and end-frame control.
//
// The legacy value `sora-2` runs `minimax-h3` and uses that model's limits and credit rates.
//
// If you specify the deprecated model value that includes the `-audio` suffix, this will be the same as included `audio` as `true`.
type V1ImageToVideoCreateBodyModelEnum string

const (
	V1ImageToVideoCreateBodyModelEnumDefault        V1ImageToVideoCreateBodyModelEnum = "default"
	V1ImageToVideoCreateBodyModelEnumGeminiOmni11   V1ImageToVideoCreateBodyModelEnum = "gemini-omni-1.1"
	V1ImageToVideoCreateBodyModelEnumGeminiOmni12   V1ImageToVideoCreateBodyModelEnum = "gemini-omni-1.2"
	V1ImageToVideoCreateBodyModelEnumHappywan       V1ImageToVideoCreateBodyModelEnum = "happywan"
	V1ImageToVideoCreateBodyModelEnumKling16        V1ImageToVideoCreateBodyModelEnum = "kling-1.6"
	V1ImageToVideoCreateBodyModelEnumKling25        V1ImageToVideoCreateBodyModelEnum = "kling-2.5"
	V1ImageToVideoCreateBodyModelEnumKling25Audio   V1ImageToVideoCreateBodyModelEnum = "kling-2.5-audio"
	V1ImageToVideoCreateBodyModelEnumKling26        V1ImageToVideoCreateBodyModelEnum = "kling-2.6"
	V1ImageToVideoCreateBodyModelEnumKling30        V1ImageToVideoCreateBodyModelEnum = "kling-3.0"
	V1ImageToVideoCreateBodyModelEnumKling40        V1ImageToVideoCreateBodyModelEnum = "kling-4.0"
	V1ImageToVideoCreateBodyModelEnumKling45Preview V1ImageToVideoCreateBodyModelEnum = "kling-4.5-preview"
	V1ImageToVideoCreateBodyModelEnumLtx2           V1ImageToVideoCreateBodyModelEnum = "ltx-2"
	V1ImageToVideoCreateBodyModelEnumLtx23          V1ImageToVideoCreateBodyModelEnum = "ltx-2.3"
	V1ImageToVideoCreateBodyModelEnumLtx25          V1ImageToVideoCreateBodyModelEnum = "ltx-2.5"
	V1ImageToVideoCreateBodyModelEnumMinimaxH3      V1ImageToVideoCreateBodyModelEnum = "minimax-h3"
	V1ImageToVideoCreateBodyModelEnumSeedance       V1ImageToVideoCreateBodyModelEnum = "seedance"
	V1ImageToVideoCreateBodyModelEnumSeedance15     V1ImageToVideoCreateBodyModelEnum = "seedance-1.5"
	V1ImageToVideoCreateBodyModelEnumSeedance20     V1ImageToVideoCreateBodyModelEnum = "seedance-2.0"
	V1ImageToVideoCreateBodyModelEnumSeedance20Fast V1ImageToVideoCreateBodyModelEnum = "seedance-2.0-fast"
	V1ImageToVideoCreateBodyModelEnumSeedance20Mini V1ImageToVideoCreateBodyModelEnum = "seedance-2.0-mini"
	V1ImageToVideoCreateBodyModelEnumSeedance25     V1ImageToVideoCreateBodyModelEnum = "seedance-2.5"
	V1ImageToVideoCreateBodyModelEnumSora2          V1ImageToVideoCreateBodyModelEnum = "sora-2"
	V1ImageToVideoCreateBodyModelEnumVeo31          V1ImageToVideoCreateBodyModelEnum = "veo3.1"
	V1ImageToVideoCreateBodyModelEnumVeo31Audio     V1ImageToVideoCreateBodyModelEnum = "veo3.1-audio"
	V1ImageToVideoCreateBodyModelEnumVeo31Lite      V1ImageToVideoCreateBodyModelEnum = "veo3.1-lite"
	V1ImageToVideoCreateBodyModelEnumWan22          V1ImageToVideoCreateBodyModelEnum = "wan-2.2"
	V1ImageToVideoCreateBodyModelEnumWan30          V1ImageToVideoCreateBodyModelEnum = "wan-3.0"
)
