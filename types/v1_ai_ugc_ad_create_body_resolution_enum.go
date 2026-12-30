package types

// Defaults to 720p with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is 480p. The API rejects resolutions unavailable for your model or account.
type V1AiUgcAdCreateBodyResolutionEnum string

const (
	V1AiUgcAdCreateBodyResolutionEnum1080p V1AiUgcAdCreateBodyResolutionEnum = "1080p"
	V1AiUgcAdCreateBodyResolutionEnum480p  V1AiUgcAdCreateBodyResolutionEnum = "480p"
	V1AiUgcAdCreateBodyResolutionEnum720p  V1AiUgcAdCreateBodyResolutionEnum = "720p"
)
