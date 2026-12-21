package video_projects

import (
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

// Delete video
//
// Delete the video project. This can’t be undone. A 204 confirms project deletion only. For completed projects, Magic Hour also attempts to remove output files.
//
// DELETE /v1/video-projects/{id}
func (c *Client) Delete(request DeleteRequest, reqModifiers ...RequestModifier) error {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "video-projects/" + sdkcore.FmtStringParam(request.Id))
	if err != nil {
		return err
	}

	// Init request
	req, err := http.NewRequest("DELETE", targetUrl.String(), nil)
	if err != nil {
		return err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return sdkcore.NewApiError(*req, *resp)
	}

	// No expected response data
	return nil

}

// List video projects
//
// Returns the authenticated account's video projects, newest first. Deleted videos are not included. Filter by status, for example `complete` for finished videos. To get download URLs, pass a project's `id` to Get video details. To fetch the next page, pass the response's next_cursor as cursor.
//
// GET /v1/video-projects
func (c *Client) List(request ListRequest, reqModifiers ...RequestModifier) (types.V1VideoProjectsListResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "video-projects")
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}

	// Query params
	params := targetUrl.Query()
	sdkcore.AddQueryParam(params, "cursor", request.Cursor, "form", true)
	sdkcore.AddQueryParam(params, "limit", request.Limit, "form", true)
	sdkcore.AddQueryParam(params, "status", request.Status, "form", true)
	targetUrl.RawQuery = params.Encode()

	// Init request
	req, err := http.NewRequest("GET", targetUrl.String(), nil)
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1VideoProjectsListResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}
	var bodyData types.V1VideoProjectsListResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1VideoProjectsListResponse{}, err
	}
	return bodyData, nil

}

// Get video details
//
// Check the progress of a video project. The `downloads` field is populated after a successful render.
//
// **Statuses**
// - `queued` — waiting to start
// - `rendering` — in progress
// - `complete` — ready; see `downloads`
// - `error` — a failure occurred (see `error`)
// - `canceled` — user canceled
// - `draft` — not used
//
// GET /v1/video-projects/{id}
func (c *Client) Get(request GetRequest, reqModifiers ...RequestModifier) (types.V1VideoProjectsGetResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "video-projects/" + sdkcore.FmtStringParam(request.Id))
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}

	// Init request
	req, err := http.NewRequest("GET", targetUrl.String(), nil)
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1VideoProjectsGetResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}
	var bodyData types.V1VideoProjectsGetResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1VideoProjectsGetResponse{}, err
	}
	return bodyData, nil

}
