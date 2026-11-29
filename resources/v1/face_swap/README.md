# v1.face_swap

## Module Functions

### Face Swap Video <a name="create"></a>

Replace facial identity in an existing video while retaining the source body, clothing, scene and performance. Supply assets.video_source, the matching video_file_path or youtube_url, and start_seconds/end_seconds. Use a replacement image for all-faces mode, or detected-face mappings for individual-faces mode. For whole-character recasting or motion transfer to a reference character, use Character Replace instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for face selection, version and plan constraints. Review identity, occlusions, temporal stability and whether other people remain unchanged.

**API Endpoint**: `POST /v1/face-swap`

#### Parameters

| Parameter          | Required | Deprecated | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      | Example                                                                                                                                                                                                                                                                                              |
| ------------------ | :------: | :--------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`           |    ✓     |     ✗      | Provide the assets for face swap. For video, The `video_source` field determines whether `video_file_path` or `youtube_url` field is used                                                                                                                                                                                                                                                                                                                                                        | `V1FaceSwapCreateBodyAssets {FaceSwapMode: nullable.NewValue(V1FaceSwapCreateBodyAssetsFaceSwapModeEnumAllFaces),ImageFilePath: nullable.NewValue("api-assets/id/1234.png"),VideoFilePath: nullable.NewValue("api-assets/id/1234.mp4"),VideoSource: V1FaceSwapCreateBodyAssetsVideoSourceEnumFile,}` |
| `└─ FaceMappings`  |    ✗     |     —      | This is the array of face mappings used for multiple face swap. The value is required if `face_swap_mode` is `individual-faces`.                                                                                                                                                                                                                                                                                                                                                                 | `[]V1FaceSwapCreateBodyAssetsFaceMappingsItem{V1FaceSwapCreateBodyAssetsFaceMappingsItem {NewFace: "api-assets/id/1234.png",OriginalFace: "api-assets/id/0-0.png",},}`                                                                                                                               |
| `└─ FaceSwapMode`  |    ✗     |     —      | Choose how to swap faces: - **all-faces** (recommended) — swap all detected faces using one source image (`source_file_path` required) - **individual-faces** — specify exact mappings using `face_mappings`                                                                                                                                                                                                                                                                                     | `V1FaceSwapCreateBodyAssetsFaceSwapModeEnumAllFaces`                                                                                                                                                                                                                                                 |
| `└─ ImageFilePath` |    ✗     |     —      | The path of the input image with the face to be swapped. The value is required if `face_swap_mode` is `all-faces`. This value is either - a direct URL to the file. The URL path must end in a supported file extension. - `file_path` field from the response of the [upload urls API](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls). See the [file upload guide](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls#input-file) for details. | `"api-assets/id/1234.png"`                                                                                                                                                                                                                                                                           |
| `└─ VideoFilePath` |    ✗     |     —      | Your video file. Required if `video_source` is `file`. This value is either - a direct URL to the file. The URL path must end in a supported file extension. - `file_path` field from the response of the [upload urls API](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls). See the [file upload guide](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls#input-file) for details.                                                             | `"api-assets/id/1234.mp4"`                                                                                                                                                                                                                                                                           |
| `└─ VideoSource`   |    ✓     |     —      | Choose your video source.                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | `V1FaceSwapCreateBodyAssetsVideoSourceEnumFile`                                                                                                                                                                                                                                                      |
| `└─ YoutubeUrl`    |    ✗     |     —      | YouTube URL (required if `video_source` is `youtube`).                                                                                                                                                                                                                                                                                                                                                                                                                                           | `"http://www.example.com"`                                                                                                                                                                                                                                                                           |
| `EndSeconds`       |    ✓     |     ✗      | End time of your clip (seconds). Must be greater than start_seconds.                                                                                                                                                                                                                                                                                                                                                                                                                             | `5.0`                                                                                                                                                                                                                                                                                                |
| `StartSeconds`     |    ✓     |     ✗      | Start time of your clip (seconds). Must be ≥ 0.                                                                                                                                                                                                                                                                                                                                                                                                                                                  | `0.0`                                                                                                                                                                                                                                                                                                |
| `Height`           |    ✗     |     ✓      | `height` is deprecated and no longer influences the output video's resolution. This field is retained only for backward compatibility and will be removed in a future release.                                                                                                                                                                                                                                                                                                                   | `nullable.NewValue(123)`                                                                                                                                                                                                                                                                             |
| `Name`             |    ✗     |     ✗      | Give your video a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                           | `"My Face Swap video"`                                                                                                                                                                                                                                                                               |
| `Style`            |    ✗     |     ✗      | Style of the face swap video.                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `V1FaceSwapCreateBodyStyle {Version: nullable.NewValue(V1FaceSwapCreateBodyStyleVersionEnumDefault),}`                                                                                                                                                                                               |
| `└─ Version`       |    ✗     |     —      | * `v1` - May preserve skin detail and texture better, but weaker identity preservation. * `v2` - Faster, sharper, better handling of hair and glasses. stronger identity preservation. * `default` - Use the version we recommend, which will change over time. This is recommended unless you need a specific earlier version. This is the default behavior.                                                                                                                                    | `V1FaceSwapCreateBodyStyleVersionEnumDefault`                                                                                                                                                                                                                                                        |
| `Width`            |    ✗     |     ✓      | `width` is deprecated and no longer influences the output video's resolution. This field is retained only for backward compatibility and will be removed in a future release.                                                                                                                                                                                                                                                                                                                    | `nullable.NewValue(123)`                                                                                                                                                                                                                                                                             |

#### Example Snippet

```go
package main

import (
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	face_swap "github.com/magichourhq/magic-hour-go/resources/v1/face_swap"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	res, err := client.V1.FaceSwap.Create(face_swap.CreateRequest{
		Assets: types.V1FaceSwapCreateBodyAssets{
			FaceSwapMode:  nullable.NewValue(types.V1FaceSwapCreateBodyAssetsFaceSwapModeEnumAllFaces),
			ImageFilePath: nullable.NewValue("api-assets/id/1234.png"),
			VideoFilePath: nullable.NewValue("api-assets/id/1234.mp4"),
			VideoSource:   types.V1FaceSwapCreateBodyAssetsVideoSourceEnumFile,
		},
		EndSeconds:   5.0,
		Name:         nullable.NewValue("My Face Swap video"),
		StartSeconds: 0.0,
		Style: nullable.NewValue(types.V1FaceSwapCreateBodyStyle{
			Version: nullable.NewValue(types.V1FaceSwapCreateBodyStyleVersionEnumDefault),
		}),
	})
}
```

#### Response

##### Type

[V1FaceSwapCreateResponse](/types/v1_face_swap_create_response.go)

##### Example

```go
V1FaceSwapCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
