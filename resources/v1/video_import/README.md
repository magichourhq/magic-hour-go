# v1.video_import

## Module Functions

### Import Video <a name="create"></a>

Turn an uploaded video into a completed video project, so it can be downloaded and appears in the project history. Nothing is generated and no credits are charged.

**API Endpoint**: `POST /v1/video-import`

#### Parameters

| Parameter          | Required | Description                                                                      | Example                                                                                                            |
| ------------------ | :------: | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| `Assets`           |    ✓     |                                                                                  | `V1VideoImportCreateBodyAssets {ImageFilePath: "api-assets/id/1234.png",VideoFilePath: "api-assets/id/1234.mp4",}` |
| `└─ ImageFilePath` |    ✓     | Poster image shown for the video. The file_path returned by the upload urls API. | `"api-assets/id/1234.png"`                                                                                         |
| `└─ VideoFilePath` |    ✓     | Video to import. The file_path returned by the upload urls API.                  | `"api-assets/id/1234.mp4"`                                                                                         |
| `EndSeconds`       |    ✓     | End time of your clip (seconds). Must be greater than start_seconds.             | `5.0`                                                                                                              |
| `Name`             |    ✗     | Give your video a custom name for easy identification.                           | `"My Video Import video"`                                                                                          |

#### Example Snippet

```go
package main

import (
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_import "github.com/magichourhq/magic-hour-go/resources/v1/video_import"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	res, err := client.V1.VideoImport.Create(video_import.CreateRequest{
		Assets: types.V1VideoImportCreateBodyAssets{
			ImageFilePath: "api-assets/id/1234.png",
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds: 5.0,
		Name:       nullable.NewValue("My Video Import video"),
	})
}
```

#### Response

##### Type

[V1VideoImportCreateResponse](/types/v1_video_import_create_response.go)

##### Example

```go
V1VideoImportCreateResponse {
CreditsCharged: 450,
EstimatedFrameCost: 123,
Id: "cuid-example",
}
```
