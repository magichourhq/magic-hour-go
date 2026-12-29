# v1.estimate.audio

## Module Functions

### Estimate audio credits <a name="list"></a>

Get the credits an audio create request charges. Pass `tool` and the required field for that tool. For `ai-voice-generator` and `ai-voice-cloner`, pass `character_count` (1 to 10,000). For `ai-music-generator`, pass `duration` in seconds (15 to 300). Does not create a project or spend credits. It prices the fields passed here. It does not check your plan, your balance or the rest of the create request.

**API Endpoint**: `GET /v1/estimate/audio`

#### Parameters

| Parameter        | Required | Description                                                                                                            | Example                                       |
| ---------------- | :------: | ---------------------------------------------------------------------------------------------------------------------- | --------------------------------------------- |
| `Tool`           |    ✓     | The create endpoint to price, named by its path. For example `ai-voice-generator` for `POST /v1/ai-voice-generator`.   | `V1EstimateAudioListToolEnumAiVoiceGenerator` |
| `CharacterCount` |    ✗     | The number of characters in the `style.prompt` of the create request. Used by `ai-voice-generator`, `ai-voice-cloner`. | `120`                                         |
| `Duration`       |    ✗     | The `duration` of the create request. Used by `ai-music-generator`.                                                    | `123`                                         |

#### Example Snippet

```go
package main

import (
	"fmt"
	"log"
	"os"

	sdk "github.com/magichourhq/magic-hour-go/client"
	"github.com/magichourhq/magic-hour-go/nullable"
	audio "github.com/magichourhq/magic-hour-go/resources/v1/estimate/audio"
	types "github.com/magichourhq/magic-hour-go/types"
)

func main() {
	client := sdk.NewClient(
		sdk.WithBearerAuth(os.Getenv("API_TOKEN")),
	)
	estimate, err := client.V1.Estimate.Audio.List(audio.ListRequest{
		Tool:           types.V1EstimateAudioListToolEnumAiVoiceGenerator,
		CharacterCount: nullable.NewValue(120),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Estimated credits:", estimate.EstimatedCredits)
}
```

#### Response

##### Type

[V1EstimateAudioListResponse](/types/v1_estimate_audio_list_response.go)

##### Example

```go
types.V1EstimateAudioListResponse{
	EstimatedCredits: 12,
}
```
