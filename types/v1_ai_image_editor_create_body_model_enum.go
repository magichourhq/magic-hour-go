package types

// The AI model to use for image editing. Each model has different capabilities and costs.
//
// **Models:**
// - `default` - Use the model we recommend, which will change over time. This is recommended unless you need a specific model. This is the default behavior. Paid requests with more than 3 input images or a saved item use `nano-banana`.
// - `flux-2-klein` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Max additional input images: 5
//
// - `flux-3-klein` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Max additional input images: 1
//
// - `gpt-image-2` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `gpt-image-2.5-flare` - from 100 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `gpt-image-2.6-sunburst` - from 100 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 4
//
// - `krea-2` - from 10 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: free, creator, pro, business
//   - Max additional input images: 1
//
// - `mai-image-2.7` - from 75 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 4
//
// - `mai-image-2.7-flash` - from 25 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 4
//
// - `nano-banana` - from 50 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `nano-banana-2` - from 100 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `nano-banana-2-lite` - from 50 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `nano-banana-2.1` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `nano-banana-3` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `nano-banana-pro` - from 150 credits/image
//   - Supported resolutions: 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `qwen-edit` - from 10 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Max additional input images: 2
//
// - `qwen-image-2.1` - from 10 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Max additional input images: 2
//
// - `seedream-v4` - from 40 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `seedream-v4.5` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `seedream-v5-flash` - from 30 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
//
// - `seedream-v5-pro` - from 75 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: creator, pro, business
//   - Max additional input images: 9
type V1AiImageEditorCreateBodyModelEnum string

const (
	V1AiImageEditorCreateBodyModelEnumDefault            V1AiImageEditorCreateBodyModelEnum = "default"
	V1AiImageEditorCreateBodyModelEnumFlux2Klein         V1AiImageEditorCreateBodyModelEnum = "flux-2-klein"
	V1AiImageEditorCreateBodyModelEnumFlux3Klein         V1AiImageEditorCreateBodyModelEnum = "flux-3-klein"
	V1AiImageEditorCreateBodyModelEnumGptImage2          V1AiImageEditorCreateBodyModelEnum = "gpt-image-2"
	V1AiImageEditorCreateBodyModelEnumGptImage25Flare    V1AiImageEditorCreateBodyModelEnum = "gpt-image-2.5-flare"
	V1AiImageEditorCreateBodyModelEnumGptImage26Sunburst V1AiImageEditorCreateBodyModelEnum = "gpt-image-2.6-sunburst"
	V1AiImageEditorCreateBodyModelEnumKrea2              V1AiImageEditorCreateBodyModelEnum = "krea-2"
	V1AiImageEditorCreateBodyModelEnumMaiImage27         V1AiImageEditorCreateBodyModelEnum = "mai-image-2.7"
	V1AiImageEditorCreateBodyModelEnumMaiImage27Flash    V1AiImageEditorCreateBodyModelEnum = "mai-image-2.7-flash"
	V1AiImageEditorCreateBodyModelEnumNanoBanana         V1AiImageEditorCreateBodyModelEnum = "nano-banana"
	V1AiImageEditorCreateBodyModelEnumNanoBanana2        V1AiImageEditorCreateBodyModelEnum = "nano-banana-2"
	V1AiImageEditorCreateBodyModelEnumNanoBanana2Lite    V1AiImageEditorCreateBodyModelEnum = "nano-banana-2-lite"
	V1AiImageEditorCreateBodyModelEnumNanoBanana21       V1AiImageEditorCreateBodyModelEnum = "nano-banana-2.1"
	V1AiImageEditorCreateBodyModelEnumNanoBanana3        V1AiImageEditorCreateBodyModelEnum = "nano-banana-3"
	V1AiImageEditorCreateBodyModelEnumNanoBananaPro      V1AiImageEditorCreateBodyModelEnum = "nano-banana-pro"
	V1AiImageEditorCreateBodyModelEnumQwenEdit           V1AiImageEditorCreateBodyModelEnum = "qwen-edit"
	V1AiImageEditorCreateBodyModelEnumQwenImage21        V1AiImageEditorCreateBodyModelEnum = "qwen-image-2.1"
	V1AiImageEditorCreateBodyModelEnumSeedreamV4         V1AiImageEditorCreateBodyModelEnum = "seedream-v4"
	V1AiImageEditorCreateBodyModelEnumSeedreamV45        V1AiImageEditorCreateBodyModelEnum = "seedream-v4.5"
	V1AiImageEditorCreateBodyModelEnumSeedreamV5Flash    V1AiImageEditorCreateBodyModelEnum = "seedream-v5-flash"
	V1AiImageEditorCreateBodyModelEnumSeedreamV5Pro      V1AiImageEditorCreateBodyModelEnum = "seedream-v5-pro"
)
