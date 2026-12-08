package types

// The status of the video. Use Get video details to follow one video.
type V1VideoProjectsListResponseItemsItemStatusEnum string

const (
	V1VideoProjectsListResponseItemsItemStatusEnumCanceled  V1VideoProjectsListResponseItemsItemStatusEnum = "canceled"
	V1VideoProjectsListResponseItemsItemStatusEnumComplete  V1VideoProjectsListResponseItemsItemStatusEnum = "complete"
	V1VideoProjectsListResponseItemsItemStatusEnumDraft     V1VideoProjectsListResponseItemsItemStatusEnum = "draft"
	V1VideoProjectsListResponseItemsItemStatusEnumError     V1VideoProjectsListResponseItemsItemStatusEnum = "error"
	V1VideoProjectsListResponseItemsItemStatusEnumQueued    V1VideoProjectsListResponseItemsItemStatusEnum = "queued"
	V1VideoProjectsListResponseItemsItemStatusEnumRendering V1VideoProjectsListResponseItemsItemStatusEnum = "rendering"
)
