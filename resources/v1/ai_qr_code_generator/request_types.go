package ai_qr_code_generator

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
	types "github.com/magichourhq/magic-hour-go/types"
)

// CreateRequest
type CreateRequest struct {
	// The content of the QR code, up to 1273 UTF-8 bytes.
	Content string `json:"content"`
	// Give your image a custom name for easy identification.
	Name  nullable.Nullable[string]                `json:"name,omitempty"`
	Style types.V1AiQrCodeGeneratorCreateBodyStyle `json:"style"`
}
