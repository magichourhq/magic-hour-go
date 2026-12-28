package upload_urls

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

// Generate asset upload urls
//
// Generates a list of pre-signed upload URLs for the assets required. This API is only necessary if you want to upload to Magic Hour's storage. Refer to the [Input Files Guide](https://docs.magichour.ai/integration/inputs-and-outputs) for more details.
//
// The response array will match the order of items in the request body.
//
// **Valid file extensions per asset type**:
// - video: mp4, m4v, mov, webm
// - audio: mp3, wav, aac, flac, webm, weba, m4a, opus, ogg, oga, aiff, amr
// - image: png, jpg, jpeg, jpe, jfif, heic, heif, webp, avif, jp2, tiff, tif, bmp
// - gif: gif, webp, webm
//
// > Note: `gif` is only supported for face swap API `video_file_path` field.
//
// To upload an MP4 with `PUT`, run this in Bash from the folder containing `video.mp4`. At the prompt, paste the full `upload_url` for that video, including its query string, without quotes. The URL authorizes the upload. Keep it private and omit your API key.
//
// ```bash
// (
//
//	IFS= read -rsp "Paste upload_url: " upload_url || exit 1
//	printf '\n' >&2
//	status=$(curl --disable --silent --show-error --globoff --proto '=https' \
//	  --upload-file video.mp4 --output /dev/null --write-out '%{http_code}' \
//	  --url "$upload_url") || exit 1
//	if [[ "$status" != 2?? ]]; then
//	  echo "Upload failed (HTTP $status)" >&2
//	  exit 1
//	fi
//	echo "Upload complete"
//
// )
// ```
//
// After the upload succeeds, use the `file_path` from the same response item as your project input.
//
// POST /v1/files/upload-urls
func (c *Client) Create(request CreateRequest, reqModifiers ...RequestModifier) (types.V1FilesUploadUrlsCreateResponse, error) {
	// URL formatting
	targetUrl, err := c.coreClient.BuildURL("/v1/" + "files/" + "upload-urls")
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}

	// Prep body
	reqBodyBuf := &bytes.Buffer{}
	reqBody, err := json.Marshal(types.V1FilesUploadUrlsCreateBody{
		Items: request.Items,
	})
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}
	reqBodyBuf = bytes.NewBuffer([]byte(reqBody))

	// Init request
	req, err := http.NewRequest("POST", targetUrl.String(), reqBodyBuf)
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}

	// Add headers
	req.Header.Add("x-sideko-sdk-language", "Go")
	req.Header.Add("Content-Type", "application/json")

	// Add auth
	err = c.coreClient.AddAuth(req, "bearerAuth")
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}

	// Add base client & request level modifiers
	if err := c.coreClient.ApplyModifiers(req, reqModifiers); err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}

	// Dispatch request
	resp, err := c.coreClient.HttpClient.Do(req)
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}

	// Check status
	if resp.StatusCode >= 300 {
		return types.V1FilesUploadUrlsCreateResponse{}, sdkcore.NewApiError(*req, *resp)
	}

	// Handle response
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}
	var bodyData types.V1FilesUploadUrlsCreateResponse
	err = json.Unmarshal(body, &bodyData)
	if err != nil {
		return types.V1FilesUploadUrlsCreateResponse{}, err
	}
	return bodyData, nil

}
