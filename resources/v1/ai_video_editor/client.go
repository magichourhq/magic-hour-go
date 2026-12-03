package ai_video_editor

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

// AI Video Editor
//
// Edit an existing video with a text prompt.
//
// 1. Set `assets.video_file_path` to a direct video URL or the `file_path` from [Generate Upload URLs](https://docs.magichour.ai/api-reference/files/generate-asset-upload-urls).
// 2. Describe the edit in `style.prompt` and select the clip with `start_seconds` and `end_seconds`. The start time defaults to 0.
// 3. Use the returned `id` to [check the project](https://docs.magichour.ai/api-reference/video-projects/get-video-details) until its status is `complete`, then get the result from `downloads`.
//
// Credits are charged when the job is queued (`credits_charged` in the response). Failed jobs are refunded.
//
// See the [AI Video Editor](https://magichour.ai/products/ai-video-editor) for examples.
//
// POST /v1/ai-video-editor
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1AiVideoEditorCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "ai-video-editor")
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1AiVideoEditorCreateBody{
		Model:        request.Model,
		Name:         request.Name,
		References:   request.References,
		Resolution:   request.Resolution,
		StartSeconds: request.StartSeconds,
		Assets:       request.Assets,
		EndSeconds:   request.EndSeconds,
		Style:        request.Style,
	})
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1AiVideoEditorCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}
	var bodyData types.V1AiVideoEditorCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1AiVideoEditorCreateResponse{}, err
	}
	return bodyData, nil

}
