# v1.ai_video_translator

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Video Translator <a name="create"></a>

Dub a source video's speech into a supported target language while preserving the speaker's voice and synchronizing lip movements. Supply assets.video_file_path, target_language and end_seconds; start_seconds selects the segment's start. Translation, voice preservation and lip sync are included in one operation, so separate voice cloning and lip-sync jobs are unnecessary for the same dub. For an already prepared replacement recording, use the Lip Sync API instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for current language, duration, resolution and plan constraints. Review translated meaning, voice likeness and lip timing in the finished video.

**API Endpoint**: `POST /v1/ai-video-translator`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Example                                                                          |
| ------------------ | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Source video for the translation job.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | `V1AiVideoTranslatorCreateBodyAssets {VideoFilePath: "api-assets/id/1234.mp4",}` |
| `└─ VideoFilePath` |    ✓     | Source video containing the speech to translate. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.mp4"`                                                       |
| `EndSeconds`       |    ✓     | End time of your clip (seconds). Must be greater than start_seconds. The clip must be 1-30 seconds long.                                                                                                                                                                                                                                                                                                                                                                                                                  | `5.0`                                                                            |
| `TargetLanguage`   |    ✓     | Language to translate the video's speech into.                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | `V1AiVideoTranslatorCreateBodyTargetLanguageEnumSpanish`                         |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `"My Video Translator video"`                                                    |
| `Resolution`       |    ✗     | Output video resolution. Defaults to 480p. 720p and 1080p require a paid account.                                                                                                                                                                                                                                                                                                                                                                                                                                         | `V1AiVideoTranslatorCreateBodyResolutionEnum480p`                                |
| `StartSeconds`     |    ✗     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `0.0`                                                                            |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_video_translator "github.com/magichourhq/magic-hour-go/resources/v1/ai_video_translator"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiVideoTranslator.Create(ai_video_translator.CreateRequest{
		Assets: types.V1AiVideoTranslatorCreateBodyAssets{
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds:     5.0,
		Name:           nullable.NewValue("My Video Translator video"),
		Resolution:     nullable.NewValue(types.V1AiVideoTranslatorCreateBodyResolutionEnum480p),
		StartSeconds:   nullable.NewValue(0.0),
		TargetLanguage: types.V1AiVideoTranslatorCreateBodyTargetLanguageEnumSpanish,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiVideoTranslatorCreateResponse](/types/v1_ai_video_translator_create_response.go)

##### Example

```go
V1AiVideoTranslatorCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
