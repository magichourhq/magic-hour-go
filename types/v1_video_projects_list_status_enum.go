package types

// Only return videos with this status.
type V1VideoProjectsListStatusEnum string

const (
	V1VideoProjectsListStatusEnumCanceled  V1VideoProjectsListStatusEnum = "canceled"
	V1VideoProjectsListStatusEnumComplete  V1VideoProjectsListStatusEnum = "complete"
	V1VideoProjectsListStatusEnumDraft     V1VideoProjectsListStatusEnum = "draft"
	V1VideoProjectsListStatusEnumError     V1VideoProjectsListStatusEnum = "error"
	V1VideoProjectsListStatusEnumQueued    V1VideoProjectsListStatusEnum = "queued"
	V1VideoProjectsListStatusEnumRendering V1VideoProjectsListStatusEnum = "rendering"
)
