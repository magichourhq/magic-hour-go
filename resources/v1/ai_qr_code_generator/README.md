# v1.ai_qr_code_generator

## Module Functions

Set `API_TOKEN` to your Magic Hour API key.

### AI QR Code Generator <a name="create"></a>

Create an AI QR code. Each QR code costs 0 credits.

**API Endpoint**: `POST /v1/ai-qr-code-generator`

#### Parameters

| Parameter     | Required | Description                                                                                                                                                                                                                                 | Example                                                        |
| ------------- | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `Content`     |    ✓     | The content of the QR code, up to 1273 UTF-8 bytes.                                                                                                                                                                                         | `"https://magichour.ai"`                                       |
| `Style`       |    ✓     |                                                                                                                                                                                                                                             | `V1AiQrCodeGeneratorCreateBodyStyle {ArtStyle: "Watercolor",}` |
| `└─ ArtStyle` |    ✓     | To use our templates, pass in one of Watercolor, Cyberpunk City, Ink Landscape, Interior Painting, Japanese Street, Mech, Minecraft, Picasso Painting, Game Map, Spaceship, Chinese Painting, Winter Village, or pass any custom art style. | `"Watercolor"`                                                 |
| `Name`        |    ✗     | Give your image a custom name for easy identification.                                                                                                                                                                                      | `"My QR Code image"`                                           |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_qr_code_generator "github.com/magichourhq/magic-hour-go/resources/v1/ai_qr_code_generator"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiQrCodeGenerator.Create(ai_qr_code_generator.CreateRequest{
		Content: "https://magichour.ai",
		Name:    nullable.NewValue("My QR Code image"),
		Style: types.V1AiQrCodeGeneratorCreateBodyStyle{
			ArtStyle: "Watercolor",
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

[V1AiQrCodeGeneratorCreateResponse](/types/v1_ai_qr_code_generator_create_response.go)

##### Example

```go
V1AiQrCodeGeneratorCreateResponse {
CreditsCharged: 0,
FrameCost: 123,
Id: "cuid-example",
}
```
