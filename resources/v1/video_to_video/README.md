# v1.video_to_video

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Video-to-Video <a name="create"></a>

**What this API does**

Create the same Video to Video you can make in the browser, but programmatically, so you can automate it, run it at scale, or connect it to your own app or workflow.

**Good for**

- Automation and batch processing
- Adding video to video into apps, pipelines, or tools

**How it works (3 steps)**

1. Upload your inputs (video, image, or audio) with [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls) and copy the `file_path`.
2. Send a request to create a video to video job with the basic fields.
3. Check the job status until it's `complete`, then download the result from `downloads`.

**Key options**

- Inputs: usually a file, sometimes a YouTube link, depending on project type
- Resolution: output size and plan requirements vary by workflow and model. Some workflows derive output size from the input video.
- Extra fields: e.g. `face_swap_mode`, `start_seconds`/`end_seconds`, or a text prompt

**Cost**\
Credits are charged when the job is queued (`credits_charged` in the response). Tools billed per frame charge an estimate and settle to the frames that actually render once the job finishes; tools billed per second charge the final amount upfront. Failed jobs are refunded.

For detailed examples, see the [product page](https://magichour.ai/products/video-to-video).

V3 request example (upload both assets first):

```json
{"start_seconds":0,"end_seconds":2,"width":1024,"height":704,"fps":30,"fps_resolution":"HALF","style":{"art_style":"Studio Ghibli","version":"v3","model":"default"},"assets":{"video_source":"file","video_file_path":"api-assets/id/video.mp4","initial_image_path":"api-assets/id/reference.png"}}
```

V3 supports up to 1,200 output frames for square videos and 800 otherwise.

**API Endpoint**: `POST /v1/video-to-video`

#### Parameters

| Parameter             | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Example                                                                                                                                                                                                                                                                                                                                                                                                |
| --------------------- | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `Assets`              |    ✓     | Provide the assets for video-to-video. For video, The `video_source` field determines whether `video_file_path` or `youtube_url` field is used                                                                                                                                                                                                                                                                                                                                                                                  | `V1VideoToVideoCreateBodyAssets {VideoFilePath: nullable.NewValue("api-assets/id/1234.mp4"),VideoSource: V1VideoToVideoCreateBodyAssetsVideoSourceEnumFile,}`                                                                                                                                                                                                                                          |
| `└─ InitialImagePath` |    ✗     | Required for v3: an uploaded reference image path, or a completed image output owned by you. The caller supplies this image; the API does not generate it.                                                                                                                                                                                                                                                                                                                                                                      | `"api-assets/id/reference.png"`                                                                                                                                                                                                                                                                                                                                                                        |
| `└─ VideoFilePath`    |    ✗     | Your video file. Required if `video_source` is `file`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.mp4"`                                                                                                                                                                                                                                                                                                                                                                             |
| `└─ VideoSource`      |    ✓     | Choose your video source.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `V1VideoToVideoCreateBodyAssetsVideoSourceEnumFile`                                                                                                                                                                                                                                                                                                                                                    |
| `└─ YoutubeUrl`       |    ✗     | YouTube URL (required if `video_source` is `youtube`).                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `"http://www.example.com"`                                                                                                                                                                                                                                                                                                                                                                             |
| `EndSeconds`          |    ✓     | End time of your clip (seconds). Must be greater than start_seconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                            | `5.0`                                                                                                                                                                                                                                                                                                                                                                                                  |
| `StartSeconds`        |    ✓     | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `0.0`                                                                                                                                                                                                                                                                                                                                                                                                  |
| `Style`               |    ✓     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `V1VideoToVideoCreateBodyStyle {ArtStyle: V1VideoToVideoCreateBodyStyleArtStyleEnum3dRender,Model: nullable.NewValue(V1VideoToVideoCreateBodyStyleModelEnumDefault),Prompt: nullable.NewValue("A cinematic scene with warm lighting"),PromptType: nullable.NewValue(V1VideoToVideoCreateBodyStylePromptTypeEnumDefault),Version: nullable.NewValue(V1VideoToVideoCreateBodyStyleVersionEnumDefault),}` |
| `└─ ArtStyle`         |    ✓     |                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `V1VideoToVideoCreateBodyStyleArtStyleEnum3dRender`                                                                                                                                                                                                                                                                                                                                                    |
| `└─ Model`            |    ✗     | * `Dreamshaper` - a good all-around model that works for both animations as well as realism. * `Absolute Reality` - better at realism, but you'll often get similar results with Dreamshaper as well. * `Flat 2D Anime` - best for a flat illustration style that's common in most anime. * `Default` - the v3 model. * `default` - use the default recommended model for the selected art style.                                                                                                                               | `V1VideoToVideoCreateBodyStyleModelEnumDefault`                                                                                                                                                                                                                                                                                                                                                        |
| `└─ Prompt`           |    ✗     | The prompt used for the video. Prompt is required if `prompt_type` is `custom` or `append_default`. If `prompt_type` is `default`, then the `prompt` value passed will be ignored.                                                                                                                                                                                                                                                                                                                                              | `nullable.NewValue("A cinematic scene with warm lighting")`                                                                                                                                                                                                                                                                                                                                            |
| `└─ PromptType`       |    ✗     | * `default` - Use the default recommended prompt for the art style. * `custom` - Only use the prompt passed in the API. Note: for v1, lora prompt will still be auto added to apply the art style properly. * `append_default` - Add the default recommended prompt to the end of the prompt passed in the API.                                                                                                                                                                                                                 | `V1VideoToVideoCreateBodyStylePromptTypeEnumDefault`                                                                                                                                                                                                                                                                                                                                                   |
| `└─ Version`          |    ✗     | * `v1` - more detail, closer prompt adherence, and frame-by-frame previews. * `v2` - faster, more consistent, and less noisy. * `v3` - consistent styling guided by a caller-supplied reference image. Requires assets.initial_image_path and positive width/height. * `default` - use the selected art style's default version, including v3.                                                                                                                                                                                  | `V1VideoToVideoCreateBodyStyleVersionEnumDefault`                                                                                                                                                                                                                                                                                                                                                      |
| `Fps`                 |    ✗     | Source video FPS for v3 frame limits and estimated credits. Defaults to 30; final charges settle to rendered frames.                                                                                                                                                                                                                                                                                                                                                                                                            | `30.0`                                                                                                                                                                                                                                                                                                                                                                                                 |
| `FpsResolution`       |    ✗     | Determines whether the resulting video will have the same frame per second as the original video, or half. * `FULL` - the result video will have the same FPS as the input video * `HALF` - the result video will have half the FPS as the input video                                                                                                                                                                                                                                                                          | `V1VideoToVideoCreateBodyFpsResolutionEnumHalf`                                                                                                                                                                                                                                                                                                                                                        |
| `Height`              |    ✗     | Source video height in integer pixels. Required and positive for v3; ignored for v1/v2.                                                                                                                                                                                                                                                                                                                                                                                                                                         | `nullable.NewValue(704)`                                                                                                                                                                                                                                                                                                                                                                               |
| `Name`                |    ✗     | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | `"My Video to Video video"`                                                                                                                                                                                                                                                                                                                                                                            |
| `Width`               |    ✗     | Source video width in integer pixels. Required and positive for v3; ignored for v1/v2.                                                                                                                                                                                                                                                                                                                                                                                                                                          | `nullable.NewValue(1024)`                                                                                                                                                                                                                                                                                                                                                                              |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_to_video "github.com/magichourhq/magic-hour-go/resources/v1/video_to_video"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.VideoToVideo.Create(video_to_video.CreateRequest{
		Assets: types.V1VideoToVideoCreateBodyAssets{
			VideoFilePath: nullable.NewValue("api-assets/id/1234.mp4"),
			VideoSource:   types.V1VideoToVideoCreateBodyAssetsVideoSourceEnumFile,
		},
		EndSeconds:    5.0,
		Fps:           nullable.NewValue(30.0),
		FpsResolution: nullable.NewValue(types.V1VideoToVideoCreateBodyFpsResolutionEnumHalf),
		Height:        nullable.NewValue(704),
		Name:          nullable.NewValue("My Video to Video video"),
		StartSeconds:  0.0,
		Style: types.V1VideoToVideoCreateBodyStyle{
			ArtStyle:   types.V1VideoToVideoCreateBodyStyleArtStyleEnum3dRender,
			Model:      nullable.NewValue(types.V1VideoToVideoCreateBodyStyleModelEnumDefault),
			Prompt:     nullable.NewValue("A cinematic scene with warm lighting"),
			PromptType: nullable.NewValue(types.V1VideoToVideoCreateBodyStylePromptTypeEnumDefault),
			Version:    nullable.NewValue(types.V1VideoToVideoCreateBodyStyleVersionEnumDefault),
		},
		Width: nullable.NewValue(1024),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1VideoToVideoCreateResponse](/types/v1_video_to_video_create_response.go)

##### Example

```go
V1VideoToVideoCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
