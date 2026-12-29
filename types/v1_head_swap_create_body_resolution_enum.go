package types

// Use `640px` or omit all size settings for Qwen Image 2.1. It keeps the body image's shape with a 640px long edge. In group photos it targets the largest detected person, and other people may also change. `1k` and `2k` use Qwen Edit and require a paid account.
type V1HeadSwapCreateBodyResolutionEnum string

const (
	V1HeadSwapCreateBodyResolutionEnum1k    V1HeadSwapCreateBodyResolutionEnum = "1k"
	V1HeadSwapCreateBodyResolutionEnum2k    V1HeadSwapCreateBodyResolutionEnum = "2k"
	V1HeadSwapCreateBodyResolutionEnum640px V1HeadSwapCreateBodyResolutionEnum = "640px"
)
