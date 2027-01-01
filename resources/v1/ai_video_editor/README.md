# v1.ai_video_editor

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Video Editor <a name="create"></a>

Edit an existing video with a text prompt.

1. Set `assets.video_file_path` to a direct video URL or the `file_path` from [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls).
2. Describe the edit in `style.prompt` and select the clip with `start_seconds` and `end_seconds`. The start time defaults to 0.
3. Use the returned `id` to [check the project](https://docs.magichour.ai/api-reference/video-projects/get-video-details) until its status is `complete`, then get the result from `downloads`.

Credits are charged when the job is queued (`credits_charged` in the response). Failed jobs are refunded.

See the [AI Video Editor](https://magichour.ai/products/ai-video-editor) for examples.

**API Endpoint**: `POST /v1/ai-video-editor`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                                                                                                                  |
| ------------------ | :------: | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Provide the assets for video editing.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `V1AiVideoEditorCreateBodyAssets {VideoFilePath: "api-assets/id/1234.mp4",}`                                                             |
| `└─ VideoFilePath` |    ✓     | The video to edit. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.                                                                                                                                                                                                                                                                                                    | `"api-assets/id/1234.mp4"`                                                                                                               |
| `EndSeconds`       |    ✓     | End time of your clip in seconds. Must be greater than `start_seconds`. Allowed duration depends on model: `gemini-omni-1.2`: 3-15s, `wan-3.0`: 2-15s, `happywan`: 2-44s, `ltx-2.5`: 0.5-60s (30s at 1080p), `kling-4.0`: 3-30s.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | `5.0`                                                                                                                                    |
| `Style`            |    ✓     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `V1AiVideoEditorCreateBodyStyle {Prompt: "Change the car color to blue",}`                                                               |
| `└─ Prompt`        |    ✓     | The prompt used to edit the video.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `"Change the car color to blue"`                                                                                                         |
| `Model`            |    ✗     | Defaults to `gemini-omni-1.2` with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is `ltx-2.5`. * `gemini-omni-1.2`: Best for precise clips up to 15s, references, and high-resolution output. Requires Creator-level model access or higher. * `wan-3.0`: High-quality video with native audio, long clips, and end-frame control. Requires Creator-level model access or higher. * `happywan`: Clips up to 45 seconds with native audio and end-frame control. Requires Creator-level model access or higher. * `ltx-2.5`: Fastest for general scenes, long clips, audio, and rapid iteration. * `kling-4.0`: Create cinematic videos with image and video references and optional audio. Requires Creator-level model access or higher. | `V1AiVideoEditorCreateBodyModelEnumLtx25`                                                                                                |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `"My Video Editor video"`                                                                                                                |
| `References`       |    ✗     | Name references without @ and refer to them as @name in style.prompt. Names must be unique, ignoring case. Maximum 10 references total. Omit for no references. Reference images for gemini-omni-1.2, wan-3.0, happywan, kling-4.0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | `[]V1AiVideoEditorCreateBodyReferencesItem{V1AiVideoEditorCreateBodyReferencesItem {FilePath: "api-assets/id/1234.png",Name: "hero",},}` |
| `Resolution`       |    ✗     | Defaults to `720p` with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is `480p`. If that resolution is unavailable for the selected model, the API uses the lowest resolution available to your account for that model. Supported per model: `gemini-omni-1.2`: 360p, 720p, 1080p, 4k; `wan-3.0`: 480p, 720p, 1080p; `happywan`: 480p, 720p, 1080p; `ltx-2.5`: 480p, 720p, 1080p; `kling-4.0`: 720p, 1080p.                                                                                                                                                                                                                                                                                                                               | `V1AiVideoEditorCreateBodyResolutionEnum480p`                                                                                            |
| `StartSeconds`     |    ✗     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `0.0`                                                                                                                                    |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_video_editor "github.com/magichourhq/magic-hour-go/resources/v1/ai_video_editor"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiVideoEditor.Create(ai_video_editor.CreateRequest{
		Assets: types.V1AiVideoEditorCreateBodyAssets{
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds:   5.0,
		Model:        nullable.NewValue(types.V1AiVideoEditorCreateBodyModelEnumLtx25),
		Name:         nullable.NewValue("My Video Editor video"),
		Resolution:   nullable.NewValue(types.V1AiVideoEditorCreateBodyResolutionEnum480p),
		StartSeconds: nullable.NewValue(0.0),
		Style: types.V1AiVideoEditorCreateBodyStyle{
			Prompt: "Change the car color to blue",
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

[V1AiVideoEditorCreateResponse](/types/v1_ai_video_editor_create_response.go)

##### Example

```go
V1AiVideoEditorCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
