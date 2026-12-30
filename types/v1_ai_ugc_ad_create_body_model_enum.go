package types

// Defaults to kling-3.0 with a paid plan, a qualifying credit pack purchase or a successful Auto Reload. Otherwise, the default is ltx-2.5.
type V1AiUgcAdCreateBodyModelEnum string

const (
	V1AiUgcAdCreateBodyModelEnumKling30 V1AiUgcAdCreateBodyModelEnum = "kling-3.0"
	V1AiUgcAdCreateBodyModelEnumLtx25   V1AiUgcAdCreateBodyModelEnum = "ltx-2.5"
	V1AiUgcAdCreateBodyModelEnumVeo31   V1AiUgcAdCreateBodyModelEnum = "veo3.1"
)
