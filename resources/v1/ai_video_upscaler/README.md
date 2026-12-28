# v1.ai_video_upscaler

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### AI Video Upscaler <a name="create"></a>

**What this API does**

Create the same Video Upscaler you can make in the browser, but programmatically, so you can automate it, run it at scale, or connect it to your own app or workflow.

**Good for**

- Automation and batch processing
- Adding video upscaler into apps, pipelines, or tools

**How it works (3 steps)**

1. Upload your inputs (video, image, or audio) with [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls) and copy the `file_path`.
2. Send a request to create a video upscaler job with the basic fields.
3. Check the job status until it's `complete`, then download the result from `downloads`.

**Key options**

- Inputs: usually a file, sometimes a YouTube link, depending on project type
- Resolution: output size and plan requirements vary by workflow and model. Some workflows derive output size from the input video.
- Extra fields: e.g. `face_swap_mode`, `start_seconds`/`end_seconds`, or a text prompt

**Cost**\
Credits are charged when the job is queued (`credits_charged` in the response). Tools billed per frame charge an estimate and settle to the frames that actually render once the job finishes; tools billed per second charge the final amount upfront. Failed jobs are refunded.

For detailed examples, see the [product page](https://magichour.ai/products/video-upscaler).

**API Endpoint**: `POST /v1/ai-video-upscaler`

#### Parameters

| Parameter          | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Example                                                                        |
| ------------------ | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Assets`           |    ✓     | Source video for the upscale job.                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `V1AiVideoUpscalerCreateBodyAssets {VideoFilePath: "api-assets/id/1234.mp4",}` |
| `└─ VideoFilePath` |    ✓     | Video to upscale. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.mp4"`                                                     |
| `EndSeconds`       |    ✓     | End time of your clip (seconds). Must be greater than start_seconds.                                                                                                                                                                                                                                                                                                                                                                                                                       | `5.0`                                                                          |
| `Resolution`       |    ✓     | Requires a paid account. `720p` and `1080p` set the shorter side of the output. `2k` and `4k` set the longer side. The aspect ratio stays the same.                                                                                                                                                                                                                                                                                                                                        | `V1AiVideoUpscalerCreateBodyResolutionEnum1080p`                               |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                     | `"My Video Upscaler video"`                                                    |
| `StartSeconds`     |    ✗     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                            | `0.0`                                                                          |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	ai_video_upscaler "github.com/magichourhq/magic-hour-go/resources/v1/ai_video_upscaler"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.AiVideoUpscaler.Create(ai_video_upscaler.CreateRequest{
		Assets: types.V1AiVideoUpscalerCreateBodyAssets{
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds:   5.0,
		Name:         nullable.NewValue("My Video Upscaler video"),
		Resolution:   types.V1AiVideoUpscalerCreateBodyResolutionEnum1080p,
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

[V1AiVideoUpscalerCreateResponse](/types/v1_ai_video_upscaler_create_response.go)

##### Example

```go
V1AiVideoUpscalerCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
