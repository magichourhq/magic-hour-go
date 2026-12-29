# Magic Hour Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/magichourhq/magic-hour-go.svg)](https://pkg.go.dev/github.com/magichourhq/magic-hour-go)

The Magic Hour Go SDK provides convenient access to the [Magic Hour API](https://magichour.ai) for generating AI videos, images, and audio.

For full API documentation, visit [docs.magichour.ai](https://docs.magichour.ai).

Webhook documentation can be found [here](https://magichour.ai/docs/webhook).

If you have any questions, please reach out to us via [discord](https://discord.gg/JX5rgsZaJp).

## Install

For a new app, create a Go module from an empty directory.

```sh
mkdir magic-hour-quickstart
cd magic-hour-quickstart
go mod init example.com/magic-hour-quickstart
```

Install the SDK from inside your module directory.

```sh
go get -u github.com/magichourhq/magic-hour-go/client
```

## Usage

[Generate an API key](https://magichour.ai/developer), then save this as `main.go` in your Go module:

```go
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	sdk "github.com/magichourhq/magic-hour-go/client"
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	text_to_video "github.com/magichourhq/magic-hour-go/resources/v1/text_to_video"
	video_projects "github.com/magichourhq/magic-hour-go/resources/v1/video_projects"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(sdk.WithBearerAuth(os.Getenv("API_TOKEN")))

	project, err := client.V1.TextToVideo.Create(text_to_video.CreateRequest{
		Name:        nullable.NewValue("Text to Video quickstart"),
		Model:       nullable.NewValue(types.V1TextToVideoCreateBodyModelEnumMinimaxH3),
		Resolution:  nullable.NewValue(types.V1TextToVideoCreateBodyResolutionEnum480p),
		AspectRatio: nullable.NewValue(types.V1TextToVideoCreateBodyAspectRatioEnum169),
		EndSeconds:  5,
		Style: types.V1TextToVideoCreateBodyStyle{
			Prompt: "a dog running through a meadow",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Project ID:", project.Id)

	// Rendering takes a while, so check until the project finishes.
	for {
		video, err := client.V1.VideoProjects.Get(video_projects.GetRequest{Id: project.Id})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Status:", video.Status)

		switch video.Status {
		case types.V1VideoProjectsGetResponseStatusEnumComplete:
			fmt.Println("Download URL:", video.Downloads[0].Url)
			return
		case types.V1VideoProjectsGetResponseStatusEnumError, types.V1VideoProjectsGetResponseStatusEnumCanceled:
			os.Exit(1)
		}
		time.Sleep(5 * time.Second)
	}
}
```

Run this in Bash. It uses your exported `API_TOKEN` or prompts for your key without displaying it. This creates a video, uses credits, and prints a download URL.

```bash
(
  if [ -z "${API_TOKEN:-}" ]; then
    printf 'Magic Hour API key: ' >&2
    IFS= read -rs API_TOKEN
    printf '\n' >&2
  fi
  API_TOKEN="${API_TOKEN:?An API key is required}" go run main.go
)
```

> [!WARNING]
> Any API call that renders a video will utilize frames in your account.

## Idempotent Requests

Project create endpoints accept an `Idempotency-Key` header, so you can safely retry a request without creating or paying for a second project. Repeating a key within 24 hours returns the original project. Keys are shared across your account, so use a new key, such as a UUID, for each project.

Save this as `main.go` in a Go module with the SDK installed. Set `API_TOKEN` and choose a unique `IDEMPOTENCY_KEY` for this project. Keep that key if you retry this request.

```go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	"github.com/magichourhq/magic-hour-go/resources/v1/ai_image_generator"
	"github.com/magichourhq/magic-hour-go/types"
)

func main() {
	key := os.Getenv("IDEMPOTENCY_KEY")
	if key == "" {
		log.Fatal("Set IDEMPOTENCY_KEY for this project")
	}
	client := sdk.NewClient(sdk.WithBearerAuth(os.Getenv("API_TOKEN")))
	res, err := client.V1.AiImageGenerator.Create(
		ai_image_generator.CreateRequest{
			ImageCount: 1,
			Style:      types.V1AiImageGeneratorCreateBodyStyle{Prompt: "Cool image"},
		},
		func(req *http.Request) error {
			req.Header.Set("Idempotency-Key", key)
			return nil
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Project ID:", res.Id)
}
```

## Module Documentation and Snippets

### [V1.Account](resources/v1/account/README.md)

- [list](resources/v1/account/README.md#list) - Get account details

### [V1.Account.Checkout](resources/v1/account/checkout/README.md)

- [create](resources/v1/account/checkout/README.md#create) - Create checkout

### [V1.AiClothesChanger](resources/v1/ai_clothes_changer/README.md)

- [create](resources/v1/ai_clothes_changer/README.md#create) - AI Clothes Changer

### [V1.AiFaceEditor](resources/v1/ai_face_editor/README.md)

- [create](resources/v1/ai_face_editor/README.md#create) - AI Face Editor

### [V1.AiGifGenerator](resources/v1/ai_gif_generator/README.md)

- [create](resources/v1/ai_gif_generator/README.md#create) - AI GIF Generator

### [V1.AiHeadshotGenerator](resources/v1/ai_headshot_generator/README.md)

- [create](resources/v1/ai_headshot_generator/README.md#create) - AI Headshot Generator

### [V1.AiImageEditor](resources/v1/ai_image_editor/README.md)

- [create](resources/v1/ai_image_editor/README.md#create) - AI Image Editor

### [V1.AiImageGenerator](resources/v1/ai_image_generator/README.md)

- [create](resources/v1/ai_image_generator/README.md#create) - AI Image Generator

### [V1.AiImageUpscaler](resources/v1/ai_image_upscaler/README.md)

- [create](resources/v1/ai_image_upscaler/README.md#create) - AI Image Upscaler

### [V1.AiMemeGenerator](resources/v1/ai_meme_generator/README.md)

- [create](resources/v1/ai_meme_generator/README.md#create) - AI Meme Generator

### [V1.AiMusicGenerator](resources/v1/ai_music_generator/README.md)

- [create](resources/v1/ai_music_generator/README.md#create) - AI Music Generator

### [V1.AiQrCodeGenerator](resources/v1/ai_qr_code_generator/README.md)

- [create](resources/v1/ai_qr_code_generator/README.md#create) - AI QR Code Generator

### [V1.AiTalkingPhoto](resources/v1/ai_talking_photo/README.md)

- [create](resources/v1/ai_talking_photo/README.md#create) - AI Talking Photo

### [V1.AiUgcAd](resources/v1/ai_ugc_ad/README.md)

- [create](resources/v1/ai_ugc_ad/README.md#create) - AI UGC Ad Generator

### [V1.AiVideoEditor](resources/v1/ai_video_editor/README.md)

- [create](resources/v1/ai_video_editor/README.md#create) - AI Video Editor

### [V1.AiVideoTranslator](resources/v1/ai_video_translator/README.md)

- [create](resources/v1/ai_video_translator/README.md#create) - AI Video Translator

### [V1.AiVideoUpscaler](resources/v1/ai_video_upscaler/README.md)

- [create](resources/v1/ai_video_upscaler/README.md#create) - AI Video Upscaler

### [V1.AiVoiceCloner](resources/v1/ai_voice_cloner/README.md)

- [create](resources/v1/ai_voice_cloner/README.md#create) - AI Voice Cloner

### [V1.AiVoiceGenerator](resources/v1/ai_voice_generator/README.md)

- [create](resources/v1/ai_voice_generator/README.md#create) - AI Voice Generator

### [V1.Animation](resources/v1/animation/README.md)

- [create](resources/v1/animation/README.md#create) - Animation

### [V1.AudioProjects](resources/v1/audio_projects/README.md)

- [delete](resources/v1/audio_projects/README.md#delete) - Delete audio
- [get](resources/v1/audio_projects/README.md#get) - Get audio details

### [V1.AudioToVideo](resources/v1/audio_to_video/README.md)

- [create](resources/v1/audio_to_video/README.md#create) - Audio-to-Video

### [V1.AutoSubtitleGenerator](resources/v1/auto_subtitle_generator/README.md)

- [create](resources/v1/auto_subtitle_generator/README.md#create) - Auto Subtitle Generator

### [V1.BodySwap](resources/v1/body_swap/README.md)

- [create](resources/v1/body_swap/README.md#create) - Body Swap

### [V1.CharacterReplace](resources/v1/character_replace/README.md)

- [create](resources/v1/character_replace/README.md#create) - Character Replace

### [V1.Estimate.Audio](resources/v1/estimate/audio/README.md)

- [list](resources/v1/estimate/audio/README.md#list) - Estimate audio credits

### [V1.Estimate.Image](resources/v1/estimate/image/README.md)

- [list](resources/v1/estimate/image/README.md#list) - Estimate image credits

### [V1.Estimate.Video](resources/v1/estimate/video/README.md)

- [list](resources/v1/estimate/video/README.md#list) - Estimate video credits

### [V1.FaceDetection](resources/v1/face_detection/README.md)

- [create](resources/v1/face_detection/README.md#create) - Face Detection
- [get](resources/v1/face_detection/README.md#get) - Get face detection details

### [V1.FaceSwap](resources/v1/face_swap/README.md)

- [create](resources/v1/face_swap/README.md#create) - Face Swap Video

### [V1.FaceSwapPhoto](resources/v1/face_swap_photo/README.md)

- [create](resources/v1/face_swap_photo/README.md#create) - Face Swap Photo

### [V1.Files.UploadUrls](resources/v1/files/upload_urls/README.md)

- [create](resources/v1/files/upload_urls/README.md#create) - Generate asset upload urls

### [V1.HeadSwap](resources/v1/head_swap/README.md)

- [create](resources/v1/head_swap/README.md#create) - Head Swap

### [V1.ImageBackgroundRemover](resources/v1/image_background_remover/README.md)

- [create](resources/v1/image_background_remover/README.md#create) - Image Background Remover

### [V1.ImageProjects](resources/v1/image_projects/README.md)

- [delete](resources/v1/image_projects/README.md#delete) - Delete image
- [get](resources/v1/image_projects/README.md#get) - Get image details

### [V1.ImageToVideo](resources/v1/image_to_video/README.md)

- [create](resources/v1/image_to_video/README.md#create) - Image-to-Video

### [V1.LipSync](resources/v1/lip_sync/README.md)

- [create](resources/v1/lip_sync/README.md#create) - Lip Sync

### [V1.PhotoColorizer](resources/v1/photo_colorizer/README.md)

- [create](resources/v1/photo_colorizer/README.md#create) - Photo Colorizer

### [V1.SavedItems](resources/v1/saved_items/README.md)

- [list](resources/v1/saved_items/README.md#list) - List saved items

### [V1.TextToVideo](resources/v1/text_to_video/README.md)

- [create](resources/v1/text_to_video/README.md#create) - Text-to-Video

### [V1.VideoImport](resources/v1/video_import/README.md)

- [create](resources/v1/video_import/README.md#create) - Import Video

### [V1.VideoProjects](resources/v1/video_projects/README.md)

- [delete](resources/v1/video_projects/README.md#delete) - Delete video
- [get](resources/v1/video_projects/README.md#get) - Get video details
- [list](resources/v1/video_projects/README.md#list) - List video projects

### [V1.VideoToVideo](resources/v1/video_to_video/README.md)

- [create](resources/v1/video_to_video/README.md#create) - Video-to-Video

### [V1.Voices](resources/v1/voices/README.md)

- [list](resources/v1/voices/README.md#list) - List voices

<!-- MODULE DOCS END -->
