package test_video_import_client

import (
	fmt "fmt"
	testing "testing"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_import "github.com/magichourhq/magic-hour-go/resources/v1/video_import"
	types "github.com/magichourhq/magic-hour-go/types"
)

func TestCreate200SuccessAllParams(t *testing.T) {
	// Success test using all required and optional
	client := sdk.NewClient(
		sdk.WithBearerAuth("API_TOKEN"),
		sdk.WithEnv(sdk.MockServer),
	)
	res, err := client.V1.VideoImport.Create(video_import.CreateRequest{
		Assets: types.V1VideoImportCreateBodyAssets{
			ImageFilePath: "api-assets/id/1234.png",
			VideoFilePath: "api-assets/id/1234.mp4",
		},
		EndSeconds: 5.0,
		Name:       nullable.NewValue("My Video Import video"),
	})

	if err != nil {
		t.Fatalf("TestCreate200SuccessAllParams - failed making request with error: %#v", err)
	}

	fmt.Printf("response - %#v\n", res)
}
