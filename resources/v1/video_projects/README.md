# v1.video_projects

## Module Functions

Set `API_TOKEN` to your Magic Hour API key. Replace `cuid-example` with your project ID. Only run `Delete` for a project you want to remove.

### Delete video <a name="delete"></a>

Delete the video project. This can’t be undone. A 204 confirms project deletion only. For completed projects, Magic Hour also attempts to remove output files.

**API Endpoint**: `DELETE /v1/video-projects/{id}`

#### Parameters

| Parameter | Required | Description                                                                                         | Example          |
| --------- | :------: | --------------------------------------------------------------------------------------------------- | ---------------- |
| `Id`      |    ✓     | Unique ID of the video project. This value is returned by all of the POST APIs that create a video. | `"cuid-example"` |

#### Example Snippet

```go
package main

import (
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	video_projects "github.com/magichourhq/magic-hour-go/resources/v1/video_projects"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	if err := client.V1.VideoProjects.Delete(video_projects.DeleteRequest{
		Id: "cuid-example",
	}); err != nil {
		log.Fatal(err)
	}
}
```

### List video projects <a name="list"></a>

Returns the authenticated account's video projects, newest first. Deleted videos are not included. Filter by status, for example `complete` for finished videos. To get download URLs, pass a project's `id` to Get video details. To fetch the next page, pass the response's next_cursor as cursor.

**API Endpoint**: `GET /v1/video-projects`

#### Parameters

| Parameter | Required | Description                                                        | Example                                 |
| --------- | :------: | ------------------------------------------------------------------ | --------------------------------------- |
| `Cursor`  |    ✗     | Opaque pagination cursor from the previous response's next_cursor. | `"string"`                              |
| `Limit`   |    ✗     | Maximum number of videos to return. Defaults to 20.                | `20`                                    |
| `Status`  |    ✗     | Only return videos with this status.                               | `V1VideoProjectsListStatusEnumComplete` |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_projects "github.com/magichourhq/magic-hour-go/resources/v1/video_projects"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.VideoProjects.List(video_projects.ListRequest{
		Limit:  nullable.NewValue(20),
		Status: nullable.NewValue(types.V1VideoProjectsListStatusEnumComplete),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)
}
```

#### Response

##### Type

[V1VideoProjectsListResponse](/types/v1_video_projects_list_response.go)

##### Example

```go
V1VideoProjectsListResponse {
Items: []V1VideoProjectsListResponseItemsItem{
V1VideoProjectsListResponseItemsItem {
CreatedAt: "1970-01-01T00:00:00",
Id: "cuid-example",
Name: nullable.NewValue("Example Name"),
Status: V1VideoProjectsListResponseItemsItemStatusEnumComplete,
Type: "FACE_SWAP",
},
},
NextCursor: nullable.NewValue("string"),
}
```

### Get video details <a name="get"></a>

Check the progress of a video project. The `downloads` field is populated after a successful render.

**Statuses**

- `queued` — waiting to start
- `rendering` — in progress
- `complete` — ready; see `downloads`
- `error` — a failure occurred (see `error`)
- `canceled` — user canceled
- `draft` — not used

**API Endpoint**: `GET /v1/video-projects/{id}`

#### Parameters

| Parameter | Required | Description                                                                                         | Example          |
| --------- | :------: | --------------------------------------------------------------------------------------------------- | ---------------- |
| `Id`      |    ✓     | Unique ID of the video project. This value is returned by all of the POST APIs that create a video. | `"cuid-example"` |

#### Example Snippet

```go
package main

import (
	fmt "fmt"
	log "log"
	os "os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	video_projects "github.com/magichourhq/magic-hour-go/resources/v1/video_projects"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	result, err := client.V1.VideoProjects.Get(video_projects.GetRequest{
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

[V1VideoProjectsGetResponse](/types/v1_video_projects_get_response.go)

##### Example

```go
V1VideoProjectsGetResponse {
CreatedAt: "1970-01-01T00:00:00",
CreditsCharged: 450,
Download: nullable.NewValue(V1VideoProjectsGetResponseDownload {
ExpiresAt: "2099-01-01T00:00:00.000Z",
Url: "https://d28dkohlqf5vwj.cloudfront.net/api-assets/examples/face-swap-compressed.mp4",
}),
Downloads: []V1VideoProjectsGetResponseDownloadsItem{
V1VideoProjectsGetResponseDownloadsItem {
ExpiresAt: "2099-01-01T00:00:00.000Z",
Url: "https://d28dkohlqf5vwj.cloudfront.net/api-assets/examples/face-swap-compressed.mp4",
},
},
Enabled: true,
EndSeconds: 5.0,
Error: nullable.NewValue(V1VideoProjectsGetResponseError {
Code: "no_source_face",
Message: "Please use an image with a detectable face",
}),
Fps: 30.0,
Height: 674,
Id: "cuid-example",
Name: nullable.NewValue("Example Name"),
StartSeconds: 0.0,
Status: V1VideoProjectsGetResponseStatusEnumComplete,
TotalFrameCost: 123,
Type: "FACE_SWAP",
Width: 1200,
}
```
