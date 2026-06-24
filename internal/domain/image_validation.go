package domain

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

const (
	MaxImageSizeBytes = 1.5 * 1024 * 1024 // 1.5 MB
	MaxImagePixels    = 1500000           // 1.5 Megapixels

	MaxWidth  = 1365
	MaxHeight = 1365
	// Restricts to either 1024x1365 or 1365x1024 maximums
	MaxDimensionShortSide = 1024
	MaxDimensionLongSide  = 1365
)

// ValidateImageConstraints checks if an image meets the format, size, and dimension requirements.
// Returns a slice of validation error messages. Empty slice means the image is valid.
func ValidateImageConstraints(imgBytes []byte, imageSide string) []string {
	var errs []string

	// Check file size
	if len(imgBytes) > MaxImageSizeBytes {
		errs = append(errs, fmt.Sprintf("%s: [DA-0036] Image size is too big", imageSide))
	}

	// Decode image config to get dimensions and format
	config, format, err := image.DecodeConfig(bytes.NewReader(imgBytes))
	if err != nil {
		errs = append(errs, fmt.Sprintf("%s: [DA-0039] Invalid image format or corrupt file", imageSide))
		return errs // cannot proceed if corrupt
	}

	// Validate format
	switch format {
	case "jpeg", "jpg", "png", "webp", "gif":
		// Valid
	default:
		errs = append(errs, fmt.Sprintf("%s: [DA-0039] Unsupported image format '%s'. Allowed formats: jpg, jpeg, png, webp, gif", imageSide, format))
	}

	// Check resolution
	pixels := config.Width * config.Height
	if pixels > MaxImagePixels {
		errs = append(errs, fmt.Sprintf("%s: [DA-0037] Image resolution exceeds the 1.5MP limit", imageSide))
	}

	// Check dimensions (1024x1365 or 1365x1024)
	longSide := config.Width
	shortSide := config.Height
	if config.Height > config.Width {
		longSide = config.Height
		shortSide = config.Width
	}

	if longSide > MaxDimensionLongSide || shortSide > MaxDimensionShortSide {
		errs = append(errs, fmt.Sprintf("%s: [DA-0037] Image dimensions exceed the 1024x1365 / 1365x1024 limit", imageSide))
	}

	return errs
}
