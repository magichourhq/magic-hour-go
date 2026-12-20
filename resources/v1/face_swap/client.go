package face_swap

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

// Face Swap Video
//
// Replace facial identity in an existing video while retaining the source body, clothing, scene and performance. Supply assets.video_source, the matching video_file_path or youtube_url, and start_seconds/end_seconds. Use a replacement image for all-faces mode, or detected-face mappings for individual-faces mode. For whole-character recasting or motion transfer to a reference character, use Character Replace instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for face selection, version and plan constraints. Review identity, occlusions, temporal stability and whether other people remain unchanged.
//
// POST /v1/face-swap
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1FaceSwapCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "face-swap")
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1FaceSwapCreateBody{
		Height:       request.Height,
		Name:         request.Name,
		Resolution:   request.Resolution,
		Style:        request.Style,
		Width:        request.Width,
		Assets:       request.Assets,
		EndSeconds:   request.EndSeconds,
		StartSeconds: request.StartSeconds,
	})
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1FaceSwapCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}
	var bodyData types.V1FaceSwapCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1FaceSwapCreateResponse{}, err
	}
	return bodyData, nil

}
