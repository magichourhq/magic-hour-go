# v1.image_projects

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace `cuid-example` with your project ID. Only run `Delete` for a project you want to remove.

### Delete image <a name="delete"></a>

Permanently delete the rendered image(s). This action is not reversible, please be sure before deleting.

**API Endpoint**: `DELETE /v1/image-projects/{id}`

#### Parameters

| Parameter | Required | Description                                                                                          | Example          |
| --------- | :------: | ---------------------------------------------------------------------------------------------------- | ---------------- |
| `Id`      |    ✓     | Unique ID of the image project. This value is returned by all of the POST APIs that create an image. | `"cuid-example"` |

#### Example Snippet

```go
package main

import (
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	image_projects "github.com/magichourhq/magic-hour-go/resources/v1/image_projects"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	if err := client.V1.ImageProjects.Delete(image_projects.DeleteRequest{
		Id: "cuid-example",
	}); err != nil {
		log.Fatal(err)
	}
}
```

### Get image details <a name="get"></a>

Check the progress of a image project. The `downloads` field is populated after a successful render.

**Statuses**

- `queued` — waiting to start
- `rendering` — in progress
- `complete` — ready; see `downloads`
- `error` — a failure occurred (see `error`)
- `canceled` — user canceled
- `draft` — not used

**API Endpoint**: `GET /v1/image-projects/{id}`

#### Parameters

| Parameter | Required | Description                                                                                          | Example          |
| --------- | :------: | ---------------------------------------------------------------------------------------------------- | ---------------- |
| `Id`      |    ✓     | Unique ID of the image project. This value is returned by all of the POST APIs that create an image. | `"cuid-example"` |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	image_projects "github.com/magichourhq/magic-hour-go/resources/v1/image_projects"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.ImageProjects.Get(image_projects.GetRequest{
		Id: "cuid-example",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1ImageProjectsGetResponse](/types/v1_image_projects_get_response.go)

##### Example

```go
V1ImageProjectsGetResponse {
CreatedAt: "1970-01-01T00:00:00",
CreditsCharged: 5,
Downloads: []V1ImageProjectsGetResponseDownloadsItem{
V1ImageProjectsGetResponseDownloadsItem {
ExpiresAt: "2099-01-01T00:00:00.000Z",
Url: "https://d28dkohlqf5vwj.cloudfront.net/api-assets/playground/image-perfume.png",
},
},
Enabled: true,
Error: nullable.NewValue(V1ImageProjectsGetResponseError {
Code: "no_source_face",
Message: "Please use an image with a detectable face",
}),
Id: "cuid-example",
ImageCount: 1,
Name: nullable.NewValue("Example Name"),
Status: V1ImageProjectsGetResponseStatusEnumComplete,
TotalFrameCost: 123,
Type: "AI_IMAGE",
}
```
