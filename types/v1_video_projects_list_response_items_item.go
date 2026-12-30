package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Success
type V1VideoProjectsListResponseItemsItem struct {
	CreatedAt string `json:"created_at"`
	// Unique ID of the video. Use it with the [Get video Project API](https://docs.magichour.ai/api-reference/video-projects/get-video-details) to fetch status and downloads.
	Id string `json:"id"`
	// The name of the video.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// The status of the video. Use Get video details to follow one video.
	Status V1VideoProjectsListResponseItemsItemStatusEnum `json:"status"`
	// The type of the video project. Possible values are ANIMATION, AUTO_SUBTITLE, VIDEO_TO_VIDEO, FACE_SWAP, TEXT_TO_VIDEO, IMAGE_TO_VIDEO, LIP_SYNC, TALKING_PHOTO, AVATAR, VIDEO_UPSCALER, VIDEO_EDITOR, CHARACTER_REPLACE, VIDEO_COLORIZER, VIDEO_WATERMARK_REMOVER, VIDEO_COLOR_GRADER, VIDEO_TRANSLATOR, MUSIC_VIDEO, VIDEO_REMIXER, MOTION_GRAPHICS, TRANSITIONS, VIDEO_IMPORT, MUSIC_VIDEO_STORYBOARD, EXTEND, AUDIO_TO_VIDEO, VIDEO_EXPANDER, UGC_AD
	Type string `json:"type"`
}
