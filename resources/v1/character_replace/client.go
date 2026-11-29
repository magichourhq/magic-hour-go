package character_replace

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

// Character Replace
//
// Recast a subject in existing footage or transfer its motion onto a reference character. Supply assets.video_file_path, assets.image_file_path and the selected start_seconds/end_seconds interval. style.mode replace substitutes the subject in the source scene; animate transfers the performance onto the reference image's character and composition. For face-only identity changes that retain the source body and clothing, use Face Swap Video instead. Costs credits and returns a project ID; poll GET /v1/video-projects/{id} for status and downloads. Read the parameter definitions for model-dependent duration, resolution, prompt direction and subject-selection controls. Review the intended subject, character likeness, action timing and scene continuity.
//
// POST /v1/character-replace
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1CharacterReplaceCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "character-replace")
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1CharacterReplaceCreateBody{
		Model:        request.Model,
		Name:         request.Name,
		Resolution:   request.Resolution,
		StartSeconds: request.StartSeconds,
		Style:        request.Style,
		Assets:       request.Assets,
		EndSeconds:   request.EndSeconds,
	})
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1CharacterReplaceCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}
	var bodyData types.V1CharacterReplaceCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1CharacterReplaceCreateResponse{}, err
	}
	return bodyData, nil

}
