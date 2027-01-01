# v1.ai_headshot_generator

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Headshot Generator <a name="create"></a>

Create a 4:5 AI headshot. Each headshot costs 50 credits.

**API Endpoint**: `POST /v1/ai-headshot-generator`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                                                                                                                         |
| ------------------ | :------: | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Provide the assets for headshot photo                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `V1AiHeadshotGeneratorCreateBodyAssets {ImageFilePath: "api-assets/id/1234.png",}`                                                              |
| `└─ ImageFilePath` |    ✓     | The image used to generate the headshot. This image must contain one detectable face. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                                                                                      |
| `Name`             |    ✗     | Give your image a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `"My AI Headshot image"`                                                                                                                        |
| `Style`            |    ✗     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `V1AiHeadshotGeneratorCreateBodyStyle {Prompt: nullable.NewValue("Professional studio headshot with soft lighting and a neutral background"),}` |
| `└─ Prompt`        |    ✗     | Prompt used to guide the style of your headshot. We recommend omitting the prompt unless you want to customize your headshot. You can visit [AI headshot generator](https://magichour.ai/create/ai-headshot-generator) to view an example of a good prompt used for our 'Professional' style.                                                                                                                                                                                                                                                                  | `"Professional studio headshot with soft lighting and a neutral background"`                                                                    |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_headshot_generator "github.com/magichourhq/magic-hour-go/resources/v1/ai_headshot_generator"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiHeadshotGenerator.Create(ai_headshot_generator.CreateRequest{
		Assets: types.V1AiHeadshotGeneratorCreateBodyAssets{
			ImageFilePath: "api-assets/id/1234.png",
		},
		Name: nullable.NewValue("My AI Headshot image"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiHeadshotGeneratorCreateResponse](/types/v1_ai_headshot_generator_create_response.go)

##### Example

```go
V1AiHeadshotGeneratorCreateResponse {
CreditsCharged: 50,
FrameCost: 123,
Id: "cuid-example",
}
```
