package types

// Defaults to 480p. 720p and higher require a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Each started second is billed at the selected resolution. The source video limits output resolution.
type V1FaceSwapCreateBodyResolutionEnum string

const (
	V1FaceSwapCreateBodyResolutionEnum1080p V1FaceSwapCreateBodyResolutionEnum = "1080p"
	V1FaceSwapCreateBodyResolutionEnum480p  V1FaceSwapCreateBodyResolutionEnum = "480p"
	V1FaceSwapCreateBodyResolutionEnum4k    V1FaceSwapCreateBodyResolutionEnum = "4k"
	V1FaceSwapCreateBodyResolutionEnum720p  V1FaceSwapCreateBodyResolutionEnum = "720p"
)
