package types

// Defaults to 480p. 720p and higher require a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Each started second is billed at the selected resolution. The source video limits output resolution.
type V1LipSyncCreateBodyResolutionEnum string

const (
	V1LipSyncCreateBodyResolutionEnum1080p V1LipSyncCreateBodyResolutionEnum = "1080p"
	V1LipSyncCreateBodyResolutionEnum480p  V1LipSyncCreateBodyResolutionEnum = "480p"
	V1LipSyncCreateBodyResolutionEnum4k    V1LipSyncCreateBodyResolutionEnum = "4k"
	V1LipSyncCreateBodyResolutionEnum720p  V1LipSyncCreateBodyResolutionEnum = "720p"
)
