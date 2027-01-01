# v1.head_swap

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Head Swap <a name="create"></a>

Swap a head onto a body image. Images start at 10 credits. Cost depends on the selected resolution.

**API Endpoint**: `POST /v1/head-swap`

#### Parameters

| Parameter         | Required | Deprecated | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Example                                                                                                       |
| ----------------- | :------: | :--------: | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `Assets`          |    ✓     |     ✗      | Provide the body and head images for head swap                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `V1HeadSwapCreateBodyAssets {BodyFilePath: "api-assets/id/1234.png",HeadFilePath: "api-assets/id/5678.png",}` |
| `└─ BodyFilePath` |    ✓     |     —      | Image that receives the swapped head. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.   | `"api-assets/id/1234.png"`                                                                                    |
| `└─ HeadFilePath` |    ✓     |     —      | Image of the head to place on the body. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/5678.png"`                                                                                    |
| `MaxResolution`   |    ✗     |     ✓      | Deprecated: use `resolution`. Still accepted with Qwen Edit as a larger-dimension cap, limited by your plan (up to 2048px). Ignored when `resolution` is provided.                                                                                                                                                                                                                                                                                                                                               | `123`                                                                                                         |
| `Name`            |    ✗     |     ✗      | Give your image a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `"My Head Swap image"`                                                                                        |
| `Resolution`      |    ✗     |     ✗      | Use `640px` or omit all size settings for Qwen Image 2.1. It keeps the body image's shape with a 640px long edge. In group photos it targets the largest detected person, and other people may also change. `1k` and `2k` use Qwen Edit and require a paid account.                                                                                                                                                                                                                                              | `V1HeadSwapCreateBodyResolutionEnum640px`                                                                     |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	head_swap "github.com/magichourhq/magic-hour-go/resources/v1/head_swap"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.HeadSwap.Create(head_swap.CreateRequest{
		Assets: types.V1HeadSwapCreateBodyAssets{
			BodyFilePath: "api-assets/id/1234.png",
			HeadFilePath: "api-assets/id/5678.png",
		},
		Name:       nullable.NewValue("My Head Swap image"),
		Resolution: nullable.NewValue(types.V1HeadSwapCreateBodyResolutionEnum640px),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1HeadSwapCreateResponse](/types/v1_head_swap_create_response.go)

##### Example

```go
V1HeadSwapCreateResponse {
CreditsCharged: 10,
FrameCost: 123,
Id: "cuid-example",
}
```
