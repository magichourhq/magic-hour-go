# v1.video_import

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. [Upload a poster and a video](../files/upload_urls/README.md) at least five seconds long. Set `MAGIC_HOUR_POSTER_PATH` and `MAGIC_HOUR_VIDEO_PATH` to their respective `file_path` values. Use the same account for both files.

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
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_import "github.com/magichourhq/magic-hour-go/resources/v1/video_import"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	poster := os.Getenv("MAGIC_HOUR_POSTER_PATH")
	video := os.Getenv("MAGIC_HOUR_VIDEO_PATH")
	if poster == "" || video == "" {
		log.Fatal("Set MAGIC_HOUR_POSTER_PATH and MAGIC_HOUR_VIDEO_PATH to the file paths returned for your uploads")
	}
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.VideoImport.Create(video_import.CreateRequest{
		Assets: types.V1VideoImportCreateBodyAssets{
			ImageFilePath: poster,
			VideoFilePath: video,
		},
		EndSeconds: 5.0,
		Name:       nullable.NewValue("My Video Import video"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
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
