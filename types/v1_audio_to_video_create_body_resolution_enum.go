package types

// Defaults to `720p` with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is `480p`.
type V1AudioToVideoCreateBodyResolutionEnum string

const (
	V1AudioToVideoCreateBodyResolutionEnum1080p V1AudioToVideoCreateBodyResolutionEnum = "1080p"
	V1AudioToVideoCreateBodyResolutionEnum480p  V1AudioToVideoCreateBodyResolutionEnum = "480p"
	V1AudioToVideoCreateBodyResolutionEnum720p  V1AudioToVideoCreateBodyResolutionEnum = "720p"
)
