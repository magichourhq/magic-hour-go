package types

import (
	nullable "github.com/magichourhq/magic-hour-go/nullable"
)

// V1SavedItemsListResponseItemsItem
type V1SavedItemsListResponseItemsItem struct {
	Assets []V1SavedItemsListResponseItemsItemAssetsItem `json:"assets"`
	// Pass this path in the Image Editor's `assets.image_file_paths`. Collages are saved references. For a single image, include the saved item's @name in the prompt to use it as a reference, or omit the mention to edit it as a photo.
	FilePath nullable.Nullable[string] `json:"file_path,omitempty"`
	// Unique ID of the saved item.
	Id string `json:"id"`
	// User-provided name of the saved item.
	Name nullable.Nullable[string] `json:"name,omitempty"`
	// Saved item type.
	Type V1SavedItemsListResponseItemsItemTypeEnum `json:"type"`
}
