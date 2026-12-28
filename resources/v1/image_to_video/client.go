package image_to_video

import (
	bytes "bytes"
	json "encoding/json"
	io "io"
	http "net/http"

	sdkcore "github.com/magichourhq/magic-hour-go/core"
	types "github.com/magichourhq/magic-hour-go/types"
)

type Client struct {
	coreClient *sdkcore.CoreClient
}
type RequestModifier = func(req *http.Request) error

// Instantiate a new resource client
func NewClient(coreClient *sdkcore.CoreClient) *Client {
	client := Client{
		coreClient: coreClient,
	}

	return &client
}

// Image-to-Video
//
// Animate a starting image. Set `assets.image_file_path` to a direct image file URL or the `file_path` from [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls). Set `end_seconds` for the clip length and use `style.prompt` to guide the motion. For models that support an end frame, set `assets.end_image_file_path` to the final image.
//
// Sign in to [run a sample in the API Playground](https://magichour.ai/developer?tab=playground&tool=image-to-video&ref=docs-api-reference-playground&utm_source=docs&utm_medium=referral&utm_campaign=api-reference) without an API key. Running the sample uses credits.
//
// Use the returned `id` to [check the project](https://docs.magichour.ai/api-reference/video-projects/get-video-details) until its status is `complete`, then get the result from `downloads`.
//
// Credits are charged when the job is queued (`credits_charged` in the response). Failed jobs are refunded.
//
// ### Plan a 60-second landscape clip
//
// Start with a 16:9 image and set `model` to `ltx-2.5`, `end_seconds` to `60`, and `resolution` to `1080p`. One job uses 4320 credits and requires Creator-level access.
//
// The 1080p setting delivers a 1920 × 1080 video for a 16:9 source. LTX-2.5 generates at a lower resolution and upscales during export, so this setting cannot meet a native 1080p requirement.
//
// See [Image-to-Video](https://magichour.ai/products/image-to-video) for examples.
//
// POST /v1/image-to-video
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1ImageToVideoCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "image-to-video")
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1ImageToVideoCreateBody{
		Audio:      request.Audio,
		Height:     request.Height,
		Model:      request.Model,
		Name:       request.Name,
		Resolution: request.Resolution,
		Style:      request.Style,
		Width:      request.Width,
		Assets:     request.Assets,
		EndSeconds: request.EndSeconds,
	})
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1ImageToVideoCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}
	var bodyData types.V1ImageToVideoCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1ImageToVideoCreateResponse{}, err
	}
	return bodyData, nil

}
