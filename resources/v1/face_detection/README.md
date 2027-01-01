# v1.face_detection

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads. Replace `uuid-example` with the ID returned by face detection.

### Get face detection details <a name="get"></a>

Get the details of a face detection task.

Use this API to get the list of faces detected in the image or video to use in the [face swap photo](https://docs.magichour.ai/api-reference/image-projects/face-swap-photo) or [face swap video](https://docs.magichour.ai/api-reference/video-projects/face-swap-video) API calls for multi-face swaps.

When `status` is `error`, the `error` field explains why (for example `nsfw` when the content-safety filter blocked the file). It is `null` otherwise.

**API Endpoint**: `GET /v1/face-detection/{id}`

#### Parameters

| Parameter | Required | Description                                                                                                                                       | Example          |
| --------- | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| `Id`      |    ✓     | The id of the task. This value is returned by the [face detection API](https://docs.magichour.ai/api-reference/files/face-detection#response-id). | `"uuid-example"` |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	face_detection "github.com/magichourhq/magic-hour-go/resources/v1/face_detection"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.FaceDetection.Get(face_detection.GetRequest{
		Id: "uuid-example",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1FaceDetectionGetResponse](/types/v1_face_detection_get_response.go)

##### Example

```go
V1FaceDetectionGetResponse {
CreditsCharged: 0,
Error: nullable.NewValue(V1FaceDetectionGetResponseError {
Code: "no_source_face",
Message: "Please use an image with a detectable face",
}),
Faces: []V1FaceDetectionGetResponseFacesItem{
V1FaceDetectionGetResponseFacesItem {
Path: "api-assets/id/0-0.png",
Url: "https://videos.magichour.ai/api-assets/id/0-0.png",
},
},
Id: "uuid-example",
Status: V1FaceDetectionGetResponseStatusEnumComplete,
}
```

### Face Detection <a name="create"></a>

Detect faces in an image or video.

Use this API to get the list of faces detected in the image or video to use in the [face swap photo](https://docs.magichour.ai/api-reference/image-projects/face-swap-photo) or [face swap video](https://docs.magichour.ai/api-reference/video-projects/face-swap-video) API calls for multi-face swaps.

Note: Face detection is free to use for the near future. Pricing may change in the future.

**API Endpoint**: `POST /v1/face-detection`

#### Parameters

| Parameter           | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Example                                                                       |
| ------------------- | :------: | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| `Assets`            |    ✓     | Provide the assets for face detection                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | `V1FaceDetectionCreateBodyAssets {TargetFilePath: "api-assets/id/1234.png",}` |
| `└─ TargetFilePath` |    ✓     | This is the image or video where the face will be detected. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                    |
| `ConfidenceScore`   |    ✗     | Confidence threshold for filtering detected faces. * Higher values (e.g., 0.9) include only faces detected with high certainty, reducing false positives. * Lower values (e.g., 0.3) include more faces, but may increase the chance of incorrect detections.                                                                                                                                                                                                                                                                        | `0.5`                                                                         |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	face_detection "github.com/magichourhq/magic-hour-go/resources/v1/face_detection"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.FaceDetection.Create(face_detection.CreateRequest{
		Assets: types.V1FaceDetectionCreateBodyAssets{
			TargetFilePath: "api-assets/id/1234.png",
		},
		ConfidenceScore: nullable.NewValue(0.5),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1FaceDetectionCreateResponse](/types/v1_face_detection_create_response.go)

##### Example

```go
V1FaceDetectionCreateResponse {
CreditsCharged: 123,
Id: "uuid-example",
}
```
