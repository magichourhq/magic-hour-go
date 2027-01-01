# v1.audio_to_video

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Audio-to-Video <a name="create"></a>

**What this API does**

Create the same Audio to Video you can make in the browser, but programmatically, so you can automate it, run it at scale, or connect it to your own app or workflow.

**Good for**

- Automation and batch processing
- Adding audio to video into apps, pipelines, or tools

**How it works (3 steps)**

1. Upload your inputs (video, image, or audio) with [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls) and copy the `file_path`.
2. Send a request to create a audio to video job with the basic fields.
3. Check the job status until it's `complete`, then download the result from `downloads`.

**Key options**

- Inputs: usually a file, sometimes a YouTube link, depending on project type
- Resolution: output size and plan requirements vary by workflow and model. Some workflows derive output size from the input video.
- Extra fields: e.g. `face_swap_mode`, `start_seconds`/`end_seconds`, or a text prompt

**Cost**\
Credits are charged when the job is queued (`credits_charged` in the response). Tools billed per frame charge an estimate and settle to the frames that actually render once the job finishes; tools billed per second charge the final amount upfront. Failed jobs are refunded.

For detailed examples, see the [product page](https://magichour.ai/products/audio-to-video).

**API Endpoint**: `POST /v1/audio-to-video`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | Example                                                                                                                                |
| ------------------ | :------: | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     | Provide the audio file and an optional reference image.                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | `V1AudioToVideoCreateBodyAssets {AudioFilePath: "api-assets/id/1234.mp3",ImageFilePath: nullable.NewValue("api-assets/id/1234.png"),}` |
| `└─ AudioFilePath` |    ✓     | The path of the audio file. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.                         | `"api-assets/id/1234.mp3"`                                                                                                             |
| `└─ ImageFilePath` |    ✗     | Reference image for the initial frame of the video. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                                                                             |
| `EndSeconds`       |    ✓     | End time of your clip (seconds). Must be greater than start_seconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `5.0`                                                                                                                                  |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `"My Audio to Video video"`                                                                                                            |
| `Resolution`       |    ✗     | Defaults to `720p` with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is `480p`.                                                                                                                                                                                                                                                                                                                                                                                        | `V1AudioToVideoCreateBodyResolutionEnum480p`                                                                                           |
| `StartSeconds`     |    ✗     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | `0.0`                                                                                                                                  |
| `Style`            |    ✗     | Attributes used to dictate the style of the output                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | `V1AudioToVideoCreateBodyStyle {Prompt: nullable.NewValue("Car driving through a city"),}`                                             |
| `└─ Prompt`        |    ✗     | Prompt to guide the visual style of the video.                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | `"Car driving through a city"`                                                                                                         |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	audio_to_video "github.com/magichourhq/magic-hour-go/resources/v1/audio_to_video"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AudioToVideo.Create(audio_to_video.CreateRequest{
		Assets: types.V1AudioToVideoCreateBodyAssets{
			AudioFilePath: "api-assets/id/1234.mp3",
			ImageFilePath: nullable.NewValue("api-assets/id/1234.png"),
		},
		EndSeconds:   5.0,
		Name:         nullable.NewValue("My Audio to Video video"),
		Resolution:   nullable.NewValue(types.V1AudioToVideoCreateBodyResolutionEnum480p),
		StartSeconds: nullable.NewValue(0.0),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1AudioToVideoCreateResponse](/types/v1_audio_to_video_create_response.go)

##### Example

```go
V1AudioToVideoCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
