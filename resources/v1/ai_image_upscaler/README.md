# v1.ai_image_upscaler

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Image Upscaler <a name="create"></a>

Upscale your image using AI. Each 2x upscale costs 50 credits for balanced/creative modes, and 25 credits for preserve. 4x upscale costs 200 and 100 credits respectively.

**API Endpoint**: `POST /v1/ai-image-upscaler`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                                                                                         |
| ------------------ | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Provide the assets for upscaling                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | `V1AiImageUpscalerCreateBodyAssets {ImageFilePath: "api-assets/id/1234.png",}`                                  |
| `└─ ImageFilePath` |    ✓     | The image to upscale, up to 4096 pixels on each side. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                                                      |
| `ScaleFactor`      |    ✓     | Set the scale factor to 2 or 4. On Free, use 2 unless you've bought a qualifying credit pack or completed an Auto Reload. Either purchase unlocks 4x upscaling. Creator, Pro, and Business support both scale factors.                                                                                                                                                                                                                                                                                                         | `2.0`                                                                                                           |
| `Name`             |    ✗     | Give your image a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `"My Image Upscaler image"`                                                                                     |
| `Style`            |    ✗     | Style settings for the upscale. Use `mode` (`"preserve"`, `"balanced"`, or `"creative"`). Defaults to `"balanced"`.                                                                                                                                                                                                                                                                                                                                                                                                            | `V1AiImageUpscalerCreateBodyStyle {Mode: nullable.NewValue(V1AiImageUpscalerCreateBodyStyleModeEnumPreserve),}` |
| `└─ Enhancement`   |    ✗     | Deprecated: use `mode` instead. `"Resemblance"` maps to `"preserve"`. `"Balanced"` and `"Creative"` map to the same-named modes.                                                                                                                                                                                                                                                                                                                                                                                               | `V1AiImageUpscalerCreateBodyStyleEnhancementEnumBalanced`                                                       |
| `└─ Mode`          |    ✗     | The upscaling mode. `"preserve"` uses the fast pro pipeline (1× credit multiplier). `"balanced"` and `"creative"` use the creative pipeline (2× credit multiplier). `"pro"` is deprecated and maps to `"preserve"`. Defaults to `"balanced"`.                                                                                                                                                                                                                                                                                  | `V1AiImageUpscalerCreateBodyStyleModeEnumPreserve`                                                              |
| `└─ Prompt`        |    ✗     | A prompt to guide the final image. Only used when mode is `creative`.                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `"Enhance fine details and keep the image natural"`                                                             |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_image_upscaler "github.com/magichourhq/magic-hour-go/resources/v1/ai_image_upscaler"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiImageUpscaler.Create(ai_image_upscaler.CreateRequest{
		Assets: types.V1AiImageUpscalerCreateBodyAssets{
			ImageFilePath: "api-assets/id/1234.png",
		},
		Name:        nullable.NewValue("My Image Upscaler image"),
		ScaleFactor: 2.0,
		Style: nullable.NewValue(types.V1AiImageUpscalerCreateBodyStyle{
			Mode: nullable.NewValue(types.V1AiImageUpscalerCreateBodyStyleModeEnumPreserve),
		}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiImageUpscalerCreateResponse](/types/v1_ai_image_upscaler_create_response.go)

##### Example

```go
V1AiImageUpscalerCreateResponse {
CreditsCharged: 25,
FrameCost: 123,
Id: "cuid-example",
}
```
