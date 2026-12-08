package test_video_projects_client

import (
	fmt "fmt"
	testing "testing"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	video_projects "github.com/magichourhq/magic-hour-go/resources/v1/video_projects"
	types "github.com/magichourhq/magic-hour-go/types"
)

func TestDelete204SuccessAllParams(t *testing.T) {
	// Success test using all required and optional
	client := sdk.NewClient(
		sdk.WithBearerAuth("API_TOKEN"),
		sdk.WithEnv(sdk.MockServer),
	)
	err := client.V1.VideoProjects.Delete(video_projects.DeleteRequest{
		Id: "cuid-example",
	})

	if err != nil {
		t.Fatalf("TestDelete204SuccessAllParams - failed making request with error: %#v", err)
	}

}

func TestList200SuccessAllParams(t *testing.T) {
	// Success test using all required and optional
	client := sdk.NewClient(
		sdk.WithBearerAuth("API_TOKEN"),
		sdk.WithEnv(sdk.MockServer),
	)
	res, err := client.V1.VideoProjects.List(video_projects.ListRequest{
		Cursor: nullable.NewValue("string"),
		Limit:  nullable.NewValue(20),
		Status: nullable.NewValue(types.V1VideoProjectsListStatusEnumComplete),
	})

	if err != nil {
		t.Fatalf("TestList200SuccessAllParams - failed making request with error: %#v", err)
	}

	fmt.Printf("response - %#v\n", res)
}

func TestList200SuccessRequiredOnly(t *testing.T) {
	// Success test using only required fields
	client := sdk.NewClient(
		sdk.WithBearerAuth("API_TOKEN"),
		sdk.WithEnv(sdk.MockServer),
	)
	res, err := client.V1.VideoProjects.List(video_projects.ListRequest{
		Limit:  nullable.NewValue(20),
		Status: nullable.NewValue(types.V1VideoProjectsListStatusEnumComplete),
	})

	if err != nil {
		t.Fatalf("TestList200SuccessRequiredOnly - failed making request with error: %#v", err)
	}

	fmt.Printf("response - %#v\n", res)
}

func TestGet200SuccessAllParams(t *testing.T) {
	// Success test using all required and optional
	client := sdk.NewClient(
		sdk.WithBearerAuth("API_TOKEN"),
		sdk.WithEnv(sdk.MockServer),
	)
	res, err := client.V1.VideoProjects.Get(video_projects.GetRequest{
		Id: "cuid-example",
	})

	if err != nil {
		t.Fatalf("TestGet200SuccessAllParams - failed making request with error: %#v", err)
	}

	fmt.Printf("response - %#v\n", res)
}
