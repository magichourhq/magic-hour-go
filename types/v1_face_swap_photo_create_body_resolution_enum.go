package types

// 1k and higher require a paid account. Omit this field to keep the default resolution limit and flat rate.
type V1FaceSwapPhotoCreateBodyResolutionEnum string

const (
	V1FaceSwapPhotoCreateBodyResolutionEnum1k    V1FaceSwapPhotoCreateBodyResolutionEnum = "1k"
	V1FaceSwapPhotoCreateBodyResolutionEnum2k    V1FaceSwapPhotoCreateBodyResolutionEnum = "2k"
	V1FaceSwapPhotoCreateBodyResolutionEnum4k    V1FaceSwapPhotoCreateBodyResolutionEnum = "4k"
	V1FaceSwapPhotoCreateBodyResolutionEnum640px V1FaceSwapPhotoCreateBodyResolutionEnum = "640px"
)
