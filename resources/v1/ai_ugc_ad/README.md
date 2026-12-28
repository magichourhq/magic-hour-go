# v1.ai_ugc_ad

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI UGC Ad Generator <a name="create"></a>

Create a spoken presenter or ad video from a prepared image, approved script and end_seconds. Supply the image in assets.image_file_path. Synthesized dialogue is included; separate speech generation and lip sync are unnecessary for the same operation. Reuse an approved image directly; use Image Editor only for a requested visual change or a source problem that prevents the shot. For a supplied portrait and an existing recording whose performance must be preserved, use AI Talking Photo instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for model, script, duration, resolution and plan constraints. Review presenter/product likeness, spoken claims and the complete final word; exact voice matching is not promised.

**API Endpoint**: `POST /v1/ai-ugc-ad`

#### Parameters

| Parameter              | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Example                                                                 |
| ---------------------- | :------: | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| `Assets`               |    ✓     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | `V1AiUgcAdCreateBodyAssets {ImageFilePath: "api-assets/id/image.jpg",}` |
| `└─ ImageFilePath`     |    ✓     | Prepared image to animate. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/image.jpg"`                                             |
| `EndSeconds`           |    ✓     | Video duration in seconds. Supported values by model: * kling-3.0: 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15 seconds. * ltx-2.5: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 15, 20, 25, 30, 35, 40, 45, 50, 55, 60 seconds. * veo3.1: 4, 6, 8, 15, 22, 29, 36, 43, 50, 57, 64, 71, 78, 85, 92, 99, 106, 113, 120, 127, 134, 141 seconds. Free plans are limited to 5 seconds unless a credit pack has been purchased.                                                                                         | `4.0`                                                                   |
| `Script`               |    ✓     | The words the actor should speak. Character limits apply after trimming: * kling-3.0: 2304 characters. * ltx-2.5: 9804 characters. * veo3.1: 2500 characters. LTX and Kling dialogue wrappers count toward their model prompt limit.                                                                                                                                                                                                                                                                | `"Meet your new everyday essential."`                                   |
| `AdditionalProperties` |    ✗     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | `make(map[string]interface{})`                                          |
| `Model`                |    ✗     | Defaults to kling-3.0 on paid plans and ltx-2.5 on free plans.                                                                                                                                                                                                                                                                                                                                                                                                                                      | `V1AiUgcAdCreateBodyModelEnumLtx25`                                     |
| `Resolution`           |    ✗     | Defaults to 720p on paid plans and 480p on free plans. Unsupported model/resolution combinations and resolutions unavailable for your plan are rejected.                                                                                                                                                                                                                                                                                                                                            | `V1AiUgcAdCreateBodyResolutionEnum480p`                                 |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_ugc_ad "github.com/magichourhq/magic-hour-go/resources/v1/ai_ugc_ad"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiUgcAd.Create(ai_ugc_ad.CreateRequest{
		Assets: types.V1AiUgcAdCreateBodyAssets{
			ImageFilePath: "api-assets/id/image.jpg",
		},
		EndSeconds: 4.0,
		Model:      nullable.NewValue(types.V1AiUgcAdCreateBodyModelEnumLtx25),
		Resolution: nullable.NewValue(types.V1AiUgcAdCreateBodyResolutionEnum480p),
		Script:     "Meet your new everyday essential.",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiUgcAdCreateResponse](/types/v1_ai_ugc_ad_create_response.go)

##### Example

```go
V1AiUgcAdCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
