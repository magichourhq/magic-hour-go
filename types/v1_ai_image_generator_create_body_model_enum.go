package types

// The AI model to use for image generation. Each model has different capabilities and costs.
//
// **Models:**
// - `default` - Use the model we recommend, which will change over time. This is recommended unless you need a specific model. This is the default behavior.
// - `flux-2-klein` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1
//
// - `flux-3-klein` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `flux-schnell` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `gpt-image-2` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `gpt-image-2.5-flare` - from 100 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `gpt-image-2.6-sunburst` - from 100 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `krea-2` - from 10 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1
//
// - `mai-image-2.7` - from 75 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `mai-image-2.7-flash` - from 25 credits/image
//   - Supported resolutions: 1k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `nano-banana` - from 50 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `nano-banana-2` - from 100 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 4, 9, 16
//
// - `nano-banana-2-lite` - from 50 credits/image
//   - Supported resolutions: 640px, 1k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `nano-banana-2.1` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 4, 9, 16
//
// - `nano-banana-3` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 4, 9, 16
//
// - `nano-banana-pro` - from 150 credits/image
//   - Supported resolutions: 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 4, 9, 16
//
// - `qwen-image-2.1` - from 10 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `seedream-v4` - from 40 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `seedream-v4.5` - from 50 credits/image
//   - Supported resolutions: 640px, 1k, 2k, 4k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `seedream-v5-flash` - from 30 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `seedream-v5-pro` - from 75 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// - `z-image-turbo` - from 5 credits/image
//   - Supported resolutions: 640px, 1k, 2k
//   - Available for tiers: free, creator, pro, business
//   - Image count allowed: 1, 2, 3, 4
//
// **Deprecated Enum Values:**
// - `seedream` - Use `seedream-v4` instead.
type V1AiImageGeneratorCreateBodyModelEnum string

const (
	V1AiImageGeneratorCreateBodyModelEnumDefault            V1AiImageGeneratorCreateBodyModelEnum = "default"
	V1AiImageGeneratorCreateBodyModelEnumFlux2Klein         V1AiImageGeneratorCreateBodyModelEnum = "flux-2-klein"
	V1AiImageGeneratorCreateBodyModelEnumFlux3Klein         V1AiImageGeneratorCreateBodyModelEnum = "flux-3-klein"
	V1AiImageGeneratorCreateBodyModelEnumFluxSchnell        V1AiImageGeneratorCreateBodyModelEnum = "flux-schnell"
	V1AiImageGeneratorCreateBodyModelEnumGptImage2          V1AiImageGeneratorCreateBodyModelEnum = "gpt-image-2"
	V1AiImageGeneratorCreateBodyModelEnumGptImage25Flare    V1AiImageGeneratorCreateBodyModelEnum = "gpt-image-2.5-flare"
	V1AiImageGeneratorCreateBodyModelEnumGptImage26Sunburst V1AiImageGeneratorCreateBodyModelEnum = "gpt-image-2.6-sunburst"
	V1AiImageGeneratorCreateBodyModelEnumKrea2              V1AiImageGeneratorCreateBodyModelEnum = "krea-2"
	V1AiImageGeneratorCreateBodyModelEnumMaiImage27         V1AiImageGeneratorCreateBodyModelEnum = "mai-image-2.7"
	V1AiImageGeneratorCreateBodyModelEnumMaiImage27Flash    V1AiImageGeneratorCreateBodyModelEnum = "mai-image-2.7-flash"
	V1AiImageGeneratorCreateBodyModelEnumNanoBanana         V1AiImageGeneratorCreateBodyModelEnum = "nano-banana"
	V1AiImageGeneratorCreateBodyModelEnumNanoBanana2        V1AiImageGeneratorCreateBodyModelEnum = "nano-banana-2"
	V1AiImageGeneratorCreateBodyModelEnumNanoBanana2Lite    V1AiImageGeneratorCreateBodyModelEnum = "nano-banana-2-lite"
	V1AiImageGeneratorCreateBodyModelEnumNanoBanana21       V1AiImageGeneratorCreateBodyModelEnum = "nano-banana-2.1"
	V1AiImageGeneratorCreateBodyModelEnumNanoBanana3        V1AiImageGeneratorCreateBodyModelEnum = "nano-banana-3"
	V1AiImageGeneratorCreateBodyModelEnumNanoBananaPro      V1AiImageGeneratorCreateBodyModelEnum = "nano-banana-pro"
	V1AiImageGeneratorCreateBodyModelEnumQwenImage21        V1AiImageGeneratorCreateBodyModelEnum = "qwen-image-2.1"
	V1AiImageGeneratorCreateBodyModelEnumSeedream           V1AiImageGeneratorCreateBodyModelEnum = "seedream"
	V1AiImageGeneratorCreateBodyModelEnumSeedreamV4         V1AiImageGeneratorCreateBodyModelEnum = "seedream-v4"
	V1AiImageGeneratorCreateBodyModelEnumSeedreamV45        V1AiImageGeneratorCreateBodyModelEnum = "seedream-v4.5"
	V1AiImageGeneratorCreateBodyModelEnumSeedreamV5Flash    V1AiImageGeneratorCreateBodyModelEnum = "seedream-v5-flash"
	V1AiImageGeneratorCreateBodyModelEnumSeedreamV5Pro      V1AiImageGeneratorCreateBodyModelEnum = "seedream-v5-pro"
	V1AiImageGeneratorCreateBodyModelEnumZImageTurbo        V1AiImageGeneratorCreateBodyModelEnum = "z-image-turbo"
)
