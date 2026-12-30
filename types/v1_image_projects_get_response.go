package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// Success
type V1ImageProjectsGetResponse struct {
	CreatedAt string `json:"created_at"`
	// The amount of credits deducted from your account to generate the image. We charge credits right when the request is made.
	//
	// If an error occurred while generating the image(s), credits will be refunded and this field will be updated to include the refund.
	CreditsCharged int                                       `json:"credits_charged"`
	Downloads      []V1ImageProjectsGetResponseDownloadsItem `json:"downloads"`
	// Whether this resource is active. If false, it is deleted.
	Enabled bool `json:"enabled"`
	// In the case of an error, this object will contain the error encountered during video render
	Error nullable.Nullable[V1ImageProjectsGetResponseError] `json:"error,omitempty"`
	// Unique ID of the image. Use it with the [Get image Project API](https://docs.magichour.ai/api-reference/image-projects/get-image-details) to fetch status and downloads.
	Id string `json:"id"`
	// Number of images generated
	ImageCount int `json:"image_count"`
	// The name of the image.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// The status of the image.
	//
	// - `draft` - the project was created but has not been submitted for rendering
	// - `queued` - the job is waiting for an available server
	// - `rendering` - the job is being processed; the `image.started` webhook event fires when rendering begins
	// - `complete` - the job finished successfully; fires `image.completed`
	// - `error` - the job failed during processing; fires `image.errored`
	// - `canceled` - the job was manually canceled (for example from the Magic Hour web app)
	//
	// **Note:** `rendering`, `complete`, and `error` have matching webhook events; `canceled` does not - a canceled job emits no webhook event, so poll this endpoint to detect cancellation.
	Status V1ImageProjectsGetResponseStatusEnum `json:"status"`
	// Deprecated: Previously represented the number of frames (original name of our credit system) used for image generation. Use 'credits_charged' instead.
	TotalFrameCost int `json:"total_frame_cost"`
	// The type of the image project. Possible values are FACE_EDITOR, AI_IMAGE_EDITOR, GENERATIVE_FILL, URL_TO_AD, AI_SELFIE, AI_HEADSHOT, AI_INFLUENCER, AI_IMAGE, AI_MEME, CLOTHES_CHANGER, BACKGROUND_REMOVER, FACE_SWAP, IMAGE_UPSCALER, IMAGE_ENHANCER, AI_GIF, QR_CODE, PHOTO_EDITOR, PHOTO_COLORIZER, IMAGE_COLOR_GRADER, HEAD_SWAP, BODY_SWAP, STORYBOARD, IMAGE_EXPANDER
	Type string `json:"type"`
}
