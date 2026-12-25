package core

import (
	json "encoding/json"
	fmt "fmt"
	io "io"
	http "net/http"
)

type ApiError struct {
	StatusCode int
	Method     string
	Url        string
	Data       []byte
	Request    http.Request
	Response   http.Response
}

func (e ApiError) Error() string {
	text := fmt.Sprintf("Unexpected status code received %d from %s %s", e.StatusCode, e.Method, e.Url)

	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(e.Data, &body) == nil && body.Message != "" {
		text += ": " + body.Message
	}

	return text
}

func NewApiError(req http.Request, res http.Response) ApiError {
	body, _ := io.ReadAll(res.Body)

	return ApiError{
		StatusCode: res.StatusCode,
		Method:     req.Method,
		Url:        req.URL.String(),
		Data:       body,
		Request:    req,
		Response:   res,
	}
}
