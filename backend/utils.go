package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/chai2010/webp"
	_ "golang.org/x/image/bmp"
	_ "image/gif"
)

// isValidImageType checks if the content type is a valid image format
func isValidImageType(contentType string) bool {
	validTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/heic",
		"image/heif",
		"image/webp",
		"image/gif",
		"image/bmp",
		"image/x-ms-bmp",
	}

	for _, validType := range validTypes {
		if contentType == validType {
			return true
		}
	}
	return false
}

// convertImageToJPEG converts various image formats to JPEG
// Returns JPEG bytes and error if conversion fails
// Also resizes large images to reduce API costs
func convertImageToJPEG(imageBytes []byte, contentType string) ([]byte, error) {
	// If already JPEG, still decode to potentially resize
	if contentType == "image/jpeg" || contentType == "image/jpg" {
		// Check if resize is needed
		img, err := jpeg.Decode(bytes.NewReader(imageBytes))
		if err == nil {
			bounds := img.Bounds()
			width := bounds.Dx()
			height := bounds.Dy()

			// If image is reasonably sized, return as-is
			if width <= 2048 && height <= 2048 {
				return imageBytes, nil
			}

			// Otherwise, resize it
			return resizeAndEncodeJPEG(img)
		}
		// If decode fails, fall through to try conversion
	}

	// For HEIC/HEIF, try using system tools for conversion
	if contentType == "image/heic" || contentType == "image/heif" {
		converted, err := convertHEICToJPEG(imageBytes)
		if err != nil {
			return nil, fmt.Errorf("HEIC conversion failed: %w", err)
		}
		return converted, nil
	}

	var img image.Image
	var err error

	// Decode based on format
	switch contentType {
	case "image/png":
		img, err = png.Decode(bytes.NewReader(imageBytes))
	case "image/webp":
		img, err = webp.Decode(bytes.NewReader(imageBytes))
	case "image/gif", "image/bmp", "image/x-ms-bmp":
		// Use generic decoder which supports GIF, BMP via imported packages
		img, _, err = image.Decode(bytes.NewReader(imageBytes))
	default:
		// Try generic decoder
		img, _, err = image.Decode(bytes.NewReader(imageBytes))
	}

	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Resize and encode
	return resizeAndEncodeJPEG(img)
}

// resizeAndEncodeJPEG resizes an image if it's too large and encodes to JPEG
// This reduces API costs by sending smaller images
func resizeAndEncodeJPEG(img image.Image) ([]byte, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Target max dimension (OpenAI supports up to 2048px efficiently)
	const maxDimension = 512

	// Calculate new dimensions if resizing is needed
	newWidth := width
	newHeight := height

	if width > maxDimension || height > maxDimension {
		ratio := float64(width) / float64(height)

		if width > height {
			newWidth = maxDimension
			newHeight = int(float64(maxDimension) / ratio)
		} else {
			newHeight = maxDimension
			newWidth = int(float64(maxDimension) * ratio)
		}

		// Simple nearest-neighbor resize
		resized := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))

		for y := 0; y < newHeight; y++ {
			for x := 0; x < newWidth; x++ {
				srcX := x * width / newWidth
				srcY := y * height / newHeight
				resized.Set(x, y, img.At(srcX, srcY))
			}
		}

		img = resized
	}

	// Encode to JPEG with good quality but optimized size
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("failed to encode as JPEG: %w", err)
	}

	return buf.Bytes(), nil
}

// sanitizeFilename removes path traversal and returns just the base filename
func sanitizeFilename(filename string) string {
	// Get the base name to prevent path traversal
	base := filepath.Base(filename)

	// Remove any remaining potentially dangerous characters
	base = strings.ReplaceAll(base, "..", "")
	base = strings.ReplaceAll(base, "/", "")
	base = strings.ReplaceAll(base, "\\", "")

	return base
}

// encodeBase64 encodes bytes to base64 string
func encodeBase64(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// convertHEICToJPEG converts HEIC image bytes to JPEG using system tools
func convertHEICToJPEG(heicBytes []byte) ([]byte, error) {
	// Create temporary files
	tmpDir := os.TempDir()
	heicFile := filepath.Join(tmpDir, fmt.Sprintf("heic_%d.heic", os.Getpid()))
	jpegFile := filepath.Join(tmpDir, fmt.Sprintf("jpeg_%d.jpg", os.Getpid()))

	// Clean up temp files when done
	defer os.Remove(heicFile)
	defer os.Remove(jpegFile)

	// Write HEIC data to temp file
	if err := os.WriteFile(heicFile, heicBytes, 0644); err != nil {
		return nil, fmt.Errorf("failed to write temp HEIC file: %w", err)
	}

	// Try using sips (macOS) first
	if _, err := exec.LookPath("sips"); err == nil {
		cmd := exec.Command("sips", "-s", "format", "jpeg", heicFile, "--out", jpegFile)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("sips conversion failed: %w (output: %s)", err, string(output))
		}

		// Read converted JPEG
		jpegBytes, err := os.ReadFile(jpegFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read converted JPEG: %w", err)
		}

		// Verify it's a valid JPEG
		if len(jpegBytes) == 0 {
			return nil, fmt.Errorf("converted JPEG file is empty")
		}

		return jpegBytes, nil
	}

	// Try ImageMagick convert
	if _, err := exec.LookPath("convert"); err == nil {
		cmd := exec.Command("convert", heicFile, jpegFile)
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("ImageMagick conversion failed: %w", err)
		}

		jpegBytes, err := os.ReadFile(jpegFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read converted JPEG: %w", err)
		}
		return jpegBytes, nil
	}

	return nil, fmt.Errorf("no HEIC converter available (tried sips and ImageMagick)")
}

// isValidURL validates if a string is a valid HTTP/HTTPS URL
func isValidURL(urlString string) bool {
	parsedURL, err := url.Parse(urlString)
	if err != nil {
		return false
	}

	// Must be http or https
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return false
	}

	// Must have a host
	if parsedURL.Host == "" {
		return false
	}

	return true
}

// getAnalysisPrompt returns the AI prompt for nutritional analysis
func getAnalysisPrompt() string {
	return `You are a nutrition analysis expert. Analyze the food in this image and provide detailed nutritional information.

CRITICAL: Return ONLY a valid JSON object. No markdown, no code blocks, no explanation - just pure JSON.

Required JSON structure:
{
  "description": "detailed description of the food item(s)",
  "serving_size": "estimated serving size (e.g., '1 plate', '2 slices', '300g')",
  "calories": 0,
  "protein_g": 0.0,
  "fat_g": 0.0,
  "saturated_fat_g": 0.0,
  "carbohydrates_g": 0.0,
  "fiber_g": 0.0,
  "sugar_g": 0.0,
  "sodium_mg": 0.0,
  "cholesterol_mg": 0.0,
  "ingredients": ["main ingredient 1", "ingredient 2"],
  "allergens": ["potential allergen 1", "allergen 2"],
  "health_notes": "brief health insights (high protein, low carb, etc.)",
  "confidence": 0.85
}

Rules:
- All numeric fields must be numbers (not strings)
- Use 0 for unknown values (never use null or omit required fields)
- serving_size must be a string describing the portion
- ingredients should list main components you can identify
- allergens should list common allergens (dairy, nuts, gluten, etc.)
- health_notes should be 1-2 sentences about nutritional highlights
- confidence should be 0.0-1.0 based on image clarity and food recognition

If this is NOT a food image, return exactly:
{"error": "Not a food item"}

Remember: Return ONLY the JSON object, nothing else.
If unsure about exact values, provide approximate estimates based on similar foods rather than leaving fields empty.`
}
