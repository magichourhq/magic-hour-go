# v1.ai_voice_cloner

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Voice Cloner <a name="create"></a>

Clone a voice from an audio sample and generate speech.

- Each character costs 0.1 credits.
- The cost is rounded up to the nearest whole number

**API Endpoint**: `POST /v1/ai-voice-cloner`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Example                                                                                                                                                                                     |
| ------------------ | :------: | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Provide the assets for voice cloning.                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `V1AiVoiceClonerCreateBodyAssets {AudioFilePath: "api-assets/id/1234.mp3",}`                                                                                                                |
| `└─ AudioFilePath` |    ✓     | The audio used to clone the voice. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.mp3"`                                                                                                                                                                  |
| `Style`            |    ✓     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `V1AiVoiceClonerCreateBodyStyle {Language: nullable.NewValue(V1AiVoiceClonerCreateBodyStyleLanguageEnumSpanish),Prompt: "Hello, this is my cloned voice.",Speed: nullable.NewValue(1.15),}` |
| `└─ Language`      |    ✗     | Spoken language. Use a canonical lowercase language name, or auto to detect the language from the text. Defaults to auto.                                                                                                                                                                                                                                                                                                                                                                                   | `V1AiVoiceClonerCreateBodyStyleLanguageEnumSpanish`                                                                                                                                         |
| `└─ Prompt`        |    ✓     | Text used to generate speech from the cloned voice. The character limit is 10000 characters.                                                                                                                                                                                                                                                                                                                                                                                                                | `"Hello, this is my cloned voice."`                                                                                                                                                         |
| `└─ Speed`         |    ✗     | Speech speed multiplier, from 0.75 to 1.30 inclusive. Defaults to 1 (normal speed).                                                                                                                                                                                                                                                                                                                                                                                                                         | `1.15`                                                                                                                                                                                      |
| `Name`             |    ✗     | Give your audio a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `"My Voice Cloner audio"`                                                                                                                                                                   |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_voice_cloner "github.com/magichourhq/magic-hour-go/resources/v1/ai_voice_cloner"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiVoiceCloner.Create(ai_voice_cloner.CreateRequest{
		Assets: types.V1AiVoiceClonerCreateBodyAssets{
			AudioFilePath: "api-assets/id/1234.mp3",
		},
		Name: nullable.NewValue("My Voice Cloner audio"),
		Style: types.V1AiVoiceClonerCreateBodyStyle{
			Language: nullable.NewValue(types.V1AiVoiceClonerCreateBodyStyleLanguageEnumSpanish),
			Prompt:   "Hello, this is my cloned voice.",
			Speed:    nullable.NewValue(1.15),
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

[V1AiVoiceClonerCreateResponse](/types/v1_ai_voice_cloner_create_response.go)

##### Example

```go
V1AiVoiceClonerCreateResponse {
CreditsCharged: 1,
Id: "cuid-example",
}
```
