package types

// Output resolution. On Free, use 640px. Resolution determines the credits charged.
type V1BodySwapCreateBodyResolutionEnum string

const (
	V1BodySwapCreateBodyResolutionEnum1k    V1BodySwapCreateBodyResolutionEnum = "1k"
	V1BodySwapCreateBodyResolutionEnum2k    V1BodySwapCreateBodyResolutionEnum = "2k"
	V1BodySwapCreateBodyResolutionEnum4k    V1BodySwapCreateBodyResolutionEnum = "4k"
	V1BodySwapCreateBodyResolutionEnum640px V1BodySwapCreateBodyResolutionEnum = "640px"
)
