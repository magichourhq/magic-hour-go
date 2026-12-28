package text_to_video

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

// Text-to-Video
//
// Generate a video from a text prompt. A prompt-only request needs `style.prompt` and `end_seconds`. Some models also support media `references`.
//
// Sign in to [run a sample in the API Playground](https://magichour.ai/developer?tab=playground&tool=text-to-video&ref=docs-api-reference-playground&utm_source=docs&utm_medium=referral&utm_campaign=api-reference) without an API key. Running the sample uses credits.
//
// Use the returned `id` to [check the project](https://docs.magichour.ai/api-reference/video-projects/get-video-details) until its status is `complete`, then get the result from `downloads`.
//
// Credits are charged when the job is queued (`credits_charged` in the response). Failed jobs are refunded.
//
// See [Text-to-Video](https://magichour.ai/products/text-to-video) for examples.
//
// POST /v1/text-to-video
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1TextToVideoCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "text-to-video")
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1TextToVideoCreateBody{
		AspectRatio: request.AspectRatio,
		Audio:       request.Audio,
		Model:       request.Model,
		Name:        request.Name,
		Orientation: request.Orientation,
		References:  request.References,
		Resolution:  request.Resolution,
		EndSeconds:  request.EndSeconds,
		Style:       request.Style,
	})
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1TextToVideoCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}
	var bodyData types.V1TextToVideoCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1TextToVideoCreateResponse{}, err
	}
	return bodyData, nil

}
