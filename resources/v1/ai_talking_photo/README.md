# v1.ai_talking_photo

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Talking Photo <a name="create"></a>

Animate a still portrait to speak an existing recording. Supply assets.image_file_path, assets.audio_file_path and the audio interval in start_seconds/end_seconds. Reuse the portrait's likeness and supplied audio performance; review both in the finished video. This API requires audio and does not synthesize speech from text. For existing video and replacement audio, use Lip Sync. For a prepared ad image and written script with synthesized dialogue, use AI UGC Ad Generator. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for generation-mode, duration, resolution and plan constraints.

**API Endpoint**: `POST /v1/ai-talking-photo`

#### Parameters

| Parameter           | Required | Deprecated | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Example                                                                                                                                                                                                               |
| ------------------- | :------: | :--------: | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`            |    ✓     |     ✗      | Provide the assets for creating a talking photo                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `V1AiTalkingPhotoCreateBodyAssets {AudioFilePath: "api-assets/id/1234.mp3",ImageFilePath: "api-assets/id/1234.png",}`                                                                                                 |
| `└─ AudioFilePath`  |    ✓     |     —      | The audio file to sync with the image. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.mp3"`                                                                                                                                                                                            |
| `└─ ImageFilePath`  |    ✓     |     —      | The source image to animate. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.           | `"api-assets/id/1234.png"`                                                                                                                                                                                            |
| `EndSeconds`        |    ✓     |     ✗      | The end time of the input audio in seconds. Maximum clip length depends on style.generation_mode: realistic 300s, prompted 60s.                                                                                                                                                                                                                                                                                                                                                                                 | `5.0`                                                                                                                                                                                                                 |
| `StartSeconds`      |    ✓     |     ✗      | The start time of the input audio in seconds. Maximum clip length depends on style.generation_mode: realistic 300s, prompted 60s.                                                                                                                                                                                                                                                                                                                                                                               | `0.0`                                                                                                                                                                                                                 |
| `MaxResolution`     |    ✗     |     ✓      | Deprecated: use `resolution`. Still accepted as a larger-dimension cap, limited by your plan. Ignored when `resolution` is provided. After plan capping: * Below 1280 maps to `480p` (intermediate values round down). * 1280 or above maps to `720p`.                                                                                                                                                                                                                                                          | `123`                                                                                                                                                                                                                 |
| `Name`              |    ✗     |     ✗      | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `"My Talking Photo video"`                                                                                                                                                                                            |
| `Resolution`        |    ✗     |     ✗      | Output preset. Overrides `max_resolution`. Defaults to 480p in prompted mode; realistic mode uses the mapped plan maximum.                                                                                                                                                                                                                                                                                                                                                                                      | `V1AiTalkingPhotoCreateBodyResolutionEnum480p`                                                                                                                                                                        |
| `Style`             |    ✗     |     ✗      | Attributes used to dictate the style of the output                                                                                                                                                                                                                                                                                                                                                                                                                                                              | `V1AiTalkingPhotoCreateBodyStyle {GenerationMode: nullable.NewValue(V1AiTalkingPhotoCreateBodyStyleGenerationModeEnumRealistic),Prompt: nullable.NewValue("A person smiling and speaking naturally to the camera"),}` |
| `└─ GenerationMode` |    ✗     |     —      | Controls overall motion style. * `realistic` - Maintains likeness well, high quality, and reliable. * `prompted` - Slightly lower likeness; allows option to prompt scene. **Deprecated values (maintained for backward compatibility):** * `pro` - Deprecated: use `realistic` * `standard` - Deprecated: use `prompted` * `stable` - Deprecated: use `realistic` * `expressive` - Deprecated: use `prompted`                                                                                                  | `V1AiTalkingPhotoCreateBodyStyleGenerationModeEnumRealistic`                                                                                                                                                          |
| `└─ Intensity`      |    ✗     |     ✓      | Note: this value is only applicable when generation_mode is `expressive`. The value can include up to 2 decimal places. * Lower values yield more stability but can suppress mouth movement. * Higher values increase motion and expressiveness, with a higher risk of distortion.                                                                                                                                                                                                                              | `123.0`                                                                                                                                                                                                               |
| `└─ Prompt`         |    ✗     |     —      | A text prompt to guide the generation. Only applicable when generation_mode is `prompted`. This field is ignored for other modes.                                                                                                                                                                                                                                                                                                                                                                               | `"A person smiling and speaking naturally to the camera"`                                                                                                                                                             |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_talking_photo "github.com/magichourhq/magic-hour-go/resources/v1/ai_talking_photo"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiTalkingPhoto.Create(ai_talking_photo.CreateRequest{
		Assets: types.V1AiTalkingPhotoCreateBodyAssets{
			AudioFilePath: "api-assets/id/1234.mp3",
			ImageFilePath: "api-assets/id/1234.png",
		},
		EndSeconds:   5.0,
		Name:         nullable.NewValue("My Talking Photo video"),
		Resolution:   nullable.NewValue(types.V1AiTalkingPhotoCreateBodyResolutionEnum480p),
		StartSeconds: 0.0,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AiTalkingPhotoCreateResponse](/types/v1_ai_talking_photo_create_response.go)

##### Example

```go
V1AiTalkingPhotoCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
