# v1.ai_gif_generator

## Module Functions

Set `API_TOKEN` to your Magic Hour API key.

### AI GIF Generator <a name="create"></a>

Create an AI GIF. Each GIF costs 50 credits.

**API Endpoint**: `POST /v1/ai-gif-generator`

#### Parameters

| Parameter      | Required | Description                                          | Example                                                                    |
| -------------- | :------: | ---------------------------------------------------- | -------------------------------------------------------------------------- |
| `Style`        |    ✓     |                                                      | `V1AiGifGeneratorCreateBodyStyle {Prompt: "Cute dancing cat, pixel art",}` |
| `└─ Prompt`    |    ✓     | The prompt used for the GIF.                         | `"Cute dancing cat, pixel art"`                                            |
| `Name`         |    ✗     | Give your gif a custom name for easy identification. | `"My AI GIF gif"`                                                          |
| `OutputFormat` |    ✗     | The output file format for the generated animation.  | `V1AiGifGeneratorCreateBodyOutputFormatEnumGif`                            |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_gif_generator "github.com/magichourhq/magic-hour-go/resources/v1/ai_gif_generator"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiGifGenerator.Create(ai_gif_generator.CreateRequest{
		Name:         nullable.NewValue("My AI GIF gif"),
		OutputFormat: nullable.NewValue(types.V1AiGifGeneratorCreateBodyOutputFormatEnumGif),
		Style: types.V1AiGifGeneratorCreateBodyStyle{
			Prompt: "Cute dancing cat, pixel art",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiGifGeneratorCreateResponse](/types/v1_ai_gif_generator_create_response.go)

##### Example

```go
V1AiGifGeneratorCreateResponse {
CreditsCharged: 50,
FrameCost: 123,
Id: "cuid-example",
}
```
