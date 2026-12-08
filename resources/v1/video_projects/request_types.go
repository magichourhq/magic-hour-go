package video_projects

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// DeleteRequest
type DeleteRequest struct {
	// Unique ID of the video project. This value is returned by all of the POST APIs that create a video.
	Id string `json:"id"`
}

// ListRequest
type ListRequest struct {
	// Opaque pagination cursor from the previous response's next_cursor.
	Cursor nullable.Nullable[string] `json:"cursor,omitempty"`
	// Maximum number of videos to return. Defaults to 20.
	Limit nullable.Nullable[int] `json:"limit,omitempty"`
	// Only return videos with this status.
	Status nullable.Nullable[types.V1VideoProjectsListStatusEnum] `json:"status,omitempty"`
}

// GetRequest
type GetRequest struct {
	// Unique ID of the video project. This value is returned by all of the POST APIs that create a video.
	Id string `json:"id"`
}
