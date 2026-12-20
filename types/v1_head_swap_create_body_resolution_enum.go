package types

// 1k and 2k require a paid account. This setting overrides `max_resolution`.
type V1HeadSwapCreateBodyResolutionEnum string

const (
	V1HeadSwapCreateBodyResolutionEnum1k    V1HeadSwapCreateBodyResolutionEnum = "1k"
	V1HeadSwapCreateBodyResolutionEnum2k    V1HeadSwapCreateBodyResolutionEnum = "2k"
	V1HeadSwapCreateBodyResolutionEnum640px V1HeadSwapCreateBodyResolutionEnum = "640px"
)
