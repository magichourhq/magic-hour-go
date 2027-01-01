# v1.face_swap_photo

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace the `api-assets/` paths with the `file_path` values returned for your uploads.

### Face Swap Photo <a name="create"></a>

Create a face swap photo. Photos start at 10 credits. Cost depends on the selected resolution.

**API Endpoint**: `POST /v1/face-swap-photo`

#### Parameters

| Parameter           | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Example                                                                                                                                                                                                                            |
| ------------------- | :------: | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Assets`            |    ✓     | Provide the assets for face swap photo                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `V1FaceSwapPhotoCreateBodyAssets {FaceSwapMode: nullable.NewValue(V1FaceSwapPhotoCreateBodyAssetsFaceSwapModeEnumAllFaces),SourceFilePath: nullable.NewValue("api-assets/id/1234.png"),TargetFilePath: "api-assets/id/1234.png",}` |
| `└─ FaceMappings`   |    ✗     | This is the array of face mappings used for multiple face swap. The value is required if `face_swap_mode` is `individual-faces`.                                                                                                                                                                                                                                                                                                                                                                                                                                                       | `[]V1FaceSwapPhotoCreateBodyAssetsFaceMappingsItem{V1FaceSwapPhotoCreateBodyAssetsFaceMappingsItem {NewFace: "api-assets/id/1234.png",OriginalFace: "api-assets/id/0-0.png",},}`                                                   |
| `└─ FaceSwapMode`   |    ✗     | Choose how to swap faces: - **all-faces** (recommended) — swap all detected faces using one replacement image - **individual-faces** — specify exact mappings using `face_mappings`                                                                                                                                                                                                                                                                                                                                                                                                    | `V1FaceSwapPhotoCreateBodyAssetsFaceSwapModeEnumAllFaces`                                                                                                                                                                          |
| `└─ SourceFilePath` |    ✗     | This is the image from which the face is extracted. The value is required if `face_swap_mode` is `all-faces`. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account. | `"api-assets/id/1234.png"`                                                                                                                                                                                                         |
| `└─ TargetFilePath` |    ✓     | This is the image where the face from the source image will be placed. Use one of these [input file options](https://docs.magichour.ai/integration/inputs-and-outputs#input-files). - A direct file URL. The URL path must end in a supported extension. Keep any signed query parameters. - The `file_path` from a [completed upload](https://docs.magichour.ai/integration/inputs-and-outputs#upload-process) or a compatible [saved asset](https://docs.magichour.ai/integration/inputs-and-outputs#reuse-saved-assets) on the same account.                                        | `"api-assets/id/1234.png"`                                                                                                                                                                                                         |
| `Name`              |    ✗     | Give your image a custom name for easy identification.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | `"My Face Swap image"`                                                                                                                                                                                                             |
| `Resolution`        |    ✗     | 1k and higher require a paid account. Omit this field to keep the default resolution limit and flat rate.                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | `V1FaceSwapPhotoCreateBodyResolutionEnum640px`                                                                                                                                                                                     |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	face_swap_photo "github.com/magichourhq/magic-hour-go/resources/v1/face_swap_photo"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.FaceSwapPhoto.Create(face_swap_photo.CreateRequest{
		Assets: types.V1FaceSwapPhotoCreateBodyAssets{
			FaceSwapMode:   nullable.NewValue(types.V1FaceSwapPhotoCreateBodyAssetsFaceSwapModeEnumAllFaces),
			SourceFilePath: nullable.NewValue("api-assets/id/1234.png"),
			TargetFilePath: "api-assets/id/1234.png",
		},
		Name:       nullable.NewValue("My Face Swap image"),
		Resolution: nullable.NewValue(types.V1FaceSwapPhotoCreateBodyResolutionEnum640px),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1FaceSwapPhotoCreateResponse](/types/v1_face_swap_photo_create_response.go)

##### Example

```go
V1FaceSwapPhotoCreateResponse {
CreditsCharged: 10,
FrameCost: 123,
Id: "cuid-example",
}
```
