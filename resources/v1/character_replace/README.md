# v1.character_replace

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Character Replace <a name="create"></a>

Recast a subject in existing footage or transfer its motion onto a reference character. Supply assets.video_file_path, assets.image_file_path and the selected start_seconds/end_seconds interval. style.mode replace substitutes the subject in the source scene; animate transfers the performance onto the reference image's character and composition. For face-only identity changes that retain the source body and clothing, use Face Swap Video instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for model-dependent duration, resolution, prompt direction and subject-selection controls. Review the intended subject, character likeness, action timing and scene continuity.

**API Endpoint**: `POST /v1/character-replace`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Example                                                                                                                                                                                                   |
| ------------------ | :------: | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Source video and reference character image for the job.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | `V1CharacterReplaceCreateBodyAssets {ImageFilePath: "api-assets/id/5678.png",VideoFilePath: "api-assets/id/1234.mp4",}`                                                                                   |
| `└─ ImageFilePath` |    ✓     | Reference character image used as the replacement or animation target. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.                                                                                                                                                             | `"api-assets/id/5678.png"`                                                                                                                                                                                |
| `└─ VideoFilePath` |    ✓     | Source video containing the subject to replace or animate. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.                                                                                                                                                                         | `"api-assets/id/1234.mp4"`                                                                                                                                                                                |
| `EndSeconds`       |    ✓     | End time of your clip (seconds). Must be greater than start_seconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | `5.0`                                                                                                                                                                                                     |
| `Model`            |    ✗     | Model to use. Defaults to `wan-animate`. * **`wan-animate`**: 480p, 720p. Supports `points` subject selection. * **`kling-3.0`**: 720p, 1080p. Clips of 3–30 seconds in `animate` mode or 3–10 seconds in `replace` mode. Picks the main person automatically, so `points` are rejected. * **`kling-4.0`**: 720p, 1080p. Clips of 3–30 seconds in `replace` mode. Picks the main person automatically, so `points` are rejected. * **`minimax-h3`**: 480p, 720p, 1080p. Clips of 1–60 seconds in `animate` mode or 1–30 seconds in `replace` mode. Subject `points` are `replace`-only; `animate` with `selection_mode` `point` returns 422, and with `auto` or no `selection_mode` the points are ignored. | `V1CharacterReplaceCreateBodyModelEnumWanAnimate`                                                                                                                                                         |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `"My Character Replace video"`                                                                                                                                                                            |
| `Resolution`       |    ✗     | Output video resolution. Must be supported by `model`. Defaults to the lowest resolution available on your plan for that model.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `V1CharacterReplaceCreateBodyResolutionEnum480p`                                                                                                                                                          |
| `StartSeconds`     |    ✗     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `0.0`                                                                                                                                                                                                     |
| `Style`            |    ✗     | Optional style controls for replace vs animate mode and subject selection.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | `V1CharacterReplaceCreateBodyStyle {Mode: nullable.NewValue(V1CharacterReplaceCreateBodyStyleModeEnumReplace),SelectionMode: nullable.NewValue(V1CharacterReplaceCreateBodyStyleSelectionModeEnumAuto),}` |
| `└─ Mode`          |    ✗     | Processing mode. `replace` swaps the detected subject with your reference character. `animate` transfers motion from the video onto your character image.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `V1CharacterReplaceCreateBodyStyleModeEnumReplace`                                                                                                                                                        |
| `└─ Points`        |    ✗     | On-frame markers for manual subject selection. Required when `selection_mode` is `point`. Ignored when `selection_mode` is `auto` or omitted. Rejected for models without subject selection (supported by `wan-animate`, `minimax-h3`). `minimax-h3` subject `points` are `replace`-only; `animate` with `selection_mode` `point` returns 422, and with `auto` or no `selection_mode` the points are ignored. MiniMax H3 manual replacement accepts 1 to 10 points; each must satisfy `start_seconds <= time_seconds < end_seconds`.                                                                                                                                                                        | `[]V1CharacterReplaceCreateBodyStylePointsItem{V1CharacterReplaceCreateBodyStylePointsItem {PositionX: 320,PositionY: 180,TimeSeconds: 2.5,},}`                                                           |
| `└─ Prompt`        |    ✗     | Optional direction. Supported by kling-3.0, kling-4.0, minimax-h3. Maximum length in characters: `kling-3.0` 2,090 in replace mode and 2,500 in animate mode; `kling-4.0` 10,000; `minimax-h3` 2,000. Longer prompts are rejected with 422 before the project is created. For MiniMax H3 in replace mode, ignored and not saved when `selection_mode` is `point`; applies only to automatic person selection.                                                                                                                                                                                                                                                                                               | `"string"`                                                                                                                                                                                                |
| `└─ SelectionMode` |    ✗     | How to locate the subject in the source video. `auto` detects a person automatically. `point` uses your `points` to mark the subject and is supported by `wan-animate`, `minimax-h3`. `minimax-h3` subject `points` are `replace`-only; `animate` with `selection_mode` `point` returns 422, and with `auto` or no `selection_mode` the points are ignored. Defaults to `auto`.                                                                                                                                                                                                                                                                                                                             | `V1CharacterReplaceCreateBodyStyleSelectionModeEnumAuto`                                                                                                                                                  |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	character_replace "github.com/magichourhq/magic-hour-go/resources/v1/character_replace"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.CharacterReplace.Create(character_replace.CreateRequest{
		Assets: types.V1CharacterReplaceCreateBodyAssets{
			ImageFilePath: "api-assets/id/5678.png",
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds:   5.0,
		Model:        nullable.NewValue(types.V1CharacterReplaceCreateBodyModelEnumWanAnimate),
		Name:         nullable.NewValue("My Character Replace video"),
		Resolution:   nullable.NewValue(types.V1CharacterReplaceCreateBodyResolutionEnum480p),
		StartSeconds: nullable.NewValue(0.0),
		Style: nullable.NewValue(types.V1CharacterReplaceCreateBodyStyle{
			Mode:          nullable.NewValue(types.V1CharacterReplaceCreateBodyStyleModeEnumReplace),
			SelectionMode: nullable.NewValue(types.V1CharacterReplaceCreateBodyStyleSelectionModeEnumAuto),
		}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1CharacterReplaceCreateResponse](/types/v1_character_replace_create_response.go)

##### Example

```go
V1CharacterReplaceCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
