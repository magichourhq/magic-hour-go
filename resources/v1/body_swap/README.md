# v1.body_swap

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Body Swap <a name="create"></a>

Swap a person into a scene image using Nano Banana 2 Lite (640px/1k) or Nano Banana 2.1 (2k/4k). Credits depend on `resolution` (from 50 credits at 640px upward).

**API Endpoint**: `POST /v1/body-swap`

#### Parameters

| Parameter           | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Example                                                                                                          |
| ------------------- | :------: | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `Assets`            |    ✓     | Person image and scene image for body swap                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | `V1BodySwapCreateBodyAssets {PersonFilePath: "api-assets/id/1234.png",SceneFilePath: "api-assets/id/5678.png",}` |
| `└─ PersonFilePath` |    ✓     | Image of the person to place into the scene. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                                                       |
| `└─ SceneFilePath`  |    ✓     | Original scene image (background). Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.           | `"api-assets/id/5678.png"`                                                                                       |
| `Resolution`        |    ✓     | Output resolution. On Free, use 640px. Resolution determines the credits charged.                                                                                                                                                                                                                                                                                                                                                                                                                                     | `V1BodySwapCreateBodyResolutionEnum640px`                                                                        |
| `Name`              |    ✗     | Give your image a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `"My Body Swap image"`                                                                                           |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	body_swap "github.com/magichourhq/magic-hour-go/resources/v1/body_swap"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.BodySwap.Create(body_swap.CreateRequest{
		Assets: types.V1BodySwapCreateBodyAssets{
			PersonFilePath: "api-assets/id/1234.png",
			SceneFilePath:  "api-assets/id/5678.png",
		},
		Name:       nullable.NewValue("My Body Swap image"),
		Resolution: types.V1BodySwapCreateBodyResolutionEnum640px,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1BodySwapCreateResponse](/types/v1_body_swap_create_response.go)

##### Example

```go
V1BodySwapCreateResponse {
CreditsCharged: 50,
FrameCost: 123,
Id: "cuid-example",
}
```
