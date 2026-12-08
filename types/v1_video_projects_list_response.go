package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1VideoProjectsListResponse
type V1VideoProjectsListResponse struct {
	Items []V1VideoProjectsListResponseItemsItem `json:"items"`
	// Cursor for the next page, or null when there are no more videos.
	NextCursor nullable.Nullable[string] `json:"next_cursor,omitempty"`
}
