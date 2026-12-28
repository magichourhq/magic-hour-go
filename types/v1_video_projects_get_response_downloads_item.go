package types

// The download URL and expiration date of the video project
type V1VideoProjectsGetResponseDownloadsItem struct {
	ExpiresAt string `json:"expires_at"`
	Url       string `json:"url"`
}
