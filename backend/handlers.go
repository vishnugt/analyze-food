package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	openai "github.com/sashabaranov/go-openai"
)

// NutritionResponse represents the structured JSON response
type NutritionResponse struct {
	Description    string   `json:"description"`
	ServingSize    string   `json:"serving_size"`
	Calories       int      `json:"calories"`
	ProteinG       float64  `json:"protein_g"`
	FatG           float64  `json:"fat_g"`
	SaturatedFatG  float64  `json:"saturated_fat_g,omitempty"`
	CarbohydratesG float64  `json:"carbohydrates_g"`
	FiberG         float64  `json:"fiber_g,omitempty"`
	SugarG         float64  `json:"sugar_g,omitempty"`
	SodiumMg       float64  `json:"sodium_mg,omitempty"`
	CholesterolMg  float64  `json:"cholesterol_mg,omitempty"`
	Ingredients    []string `json:"ingredients,omitempty"`
	Allergens      []string `json:"allergens,omitempty"`
	HealthNotes    string   `json:"health_notes,omitempty"`
	Confidence     float64  `json:"confidence"`
}

// ErrorResponse represents error JSON
type ErrorResponse struct {
	Error string `json:"error"`
}

// pingHandler handles health check requests
func pingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"message": "Server is running",
		"time":    time.Now().Format(time.RFC3339),
	})
}

// analyzeHandler handles image analysis requests
func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Log request
	log.Printf("[%s] %s %s", time.Now().Format("2006-01-02 15:04:05"), r.Method, r.URL.Path)

	// Parse multipart form (max 6MB to account for overhead)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		sendError(w, "File too large or invalid request", http.StatusBadRequest)
		return
	}

	// Get the image file
	file, header, err := r.FormFile("image")
	if err != nil {
		sendError(w, "No image provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Validate file size (5MB max)
	if header.Size > 5<<20 {
		sendError(w, "File size exceeds 5MB limit", http.StatusBadRequest)
		return
	}

	// Validate file type
	contentType := header.Header.Get("Content-Type")
	if !isValidImageType(contentType) {
		sendError(w, "Invalid image format. Supported: JPEG, PNG, WebP, GIF, BMP, HEIC", http.StatusBadRequest)
		return
	}

	log.Printf("Processing image: %s (%.2f MB), type: %s", sanitizeFilename(header.Filename), float64(header.Size)/(1024*1024), contentType)

	// Read file bytes
	imageBytes, err := io.ReadAll(file)
	if err != nil {
		sendError(w, "Failed to read image", http.StatusInternalServerError)
		return
	}

	// Convert image to JPEG if needed (OpenAI requires JPEG or PNG)
	// This also resizes large images to save on API costs
	originalSize := len(imageBytes)
	convertedBytes, err := convertImageToJPEG(imageBytes, contentType)
	if err != nil {
		log.Printf("Image conversion error: %v", err)
		sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	convertedSize := len(convertedBytes)
	if convertedSize < originalSize {
		compressionPercent := 100 - (convertedSize * 100 / originalSize)
		log.Printf("Image optimized: %.2f MB → %.2f MB (-%d%% size reduction)",
			float64(originalSize)/(1024*1024),
			float64(convertedSize)/(1024*1024),
			compressionPercent)
	}

	// Use converted format for API
	apiContentType := "image/jpeg"
	if contentType == "image/png" {
		apiContentType = "image/png"
		convertedBytes = imageBytes // PNG doesn't need conversion
	}

	// Analyze image with OpenAI
	nutrition, err := analyzeImageWithAI(convertedBytes, apiContentType)
	if err != nil {
		log.Printf("AI analysis error: %v", err)
		sendError(w, "Analysis failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(nutrition)

	log.Printf("Analysis completed successfully for %s", sanitizeFilename(header.Filename))
}

// analyzeImageWithAI calls OpenAI Vision API to analyze the food image
func analyzeImageWithAI(imageBytes []byte, contentType string) (*NutritionResponse, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY not configured")
	}

	client := openai.NewClient(apiKey)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Determine image format
	imageFormat := "jpeg"
	if contentType == "image/png" {
		imageFormat = "png"
	}

	// Create vision request with improved prompt for structured output
	prompt := `You are a nutrition analysis expert. Analyze the food in this image and provide detailed nutritional information.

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

	req := openai.ChatCompletionRequest{
		Model:     "gpt-4o-mini",
		MaxTokens: 800,
		Messages: []openai.ChatCompletionMessage{
			{
				Role: openai.ChatMessageRoleUser,
				MultiContent: []openai.ChatMessagePart{
					{
						Type: openai.ChatMessagePartTypeText,
						Text: prompt,
					},
					{
						Type: openai.ChatMessagePartTypeImageURL,
						ImageURL: &openai.ChatMessageImageURL{
							URL:    fmt.Sprintf("data:image/%s;base64,", imageFormat) + encodeBase64(imageBytes),
							Detail: openai.ImageURLDetailAuto,
						},
					},
				},
			},
		},
	}

	resp, err := client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from AI")
	}

	// Parse the AI response
	content := resp.Choices[0].Message.Content
	log.Printf("AI Response: %s", content)

	// Clean up the response (remove markdown code blocks if present)
	content = cleanJSONResponse(content)

	// Try to parse as nutrition response
	var nutrition NutritionResponse
	if err := json.Unmarshal([]byte(content), &nutrition); err != nil {
		// Check if it's an error response
		var errResp ErrorResponse
		if json.Unmarshal([]byte(content), &errResp) == nil && errResp.Error != "" {
			return nil, fmt.Errorf(errResp.Error)
		}
		return nil, fmt.Errorf("failed to parse AI response: %w", err)
	}

	return &nutrition, nil
}

// cleanJSONResponse removes markdown code blocks and extra text from AI response
func cleanJSONResponse(content string) string {
	// Remove markdown code blocks
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	return content
}

// convertPreviewHandler converts HEIC images to JPEG for browser preview
func convertPreviewHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST requests
	if r.Method != http.MethodPost {
		sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		sendError(w, "File too large or invalid request", http.StatusBadRequest)
		return
	}

	// Get the image file
	file, header, err := r.FormFile("image")
	if err != nil {
		sendError(w, "No image provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file bytes
	imageBytes, err := io.ReadAll(file)
	if err != nil {
		sendError(w, "Failed to read image", http.StatusInternalServerError)
		return
	}

	contentType := header.Header.Get("Content-Type")
	log.Printf("Converting image for preview: %s, type: %s", sanitizeFilename(header.Filename), contentType)

	// Convert to JPEG for preview
	convertedBytes, err := convertImageToJPEG(imageBytes, contentType)
	if err != nil {
		log.Printf("Preview conversion error: %v", err)
		sendError(w, "Conversion failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return JPEG image
	w.Header().Set("Content-Type", "image/jpeg")
	w.WriteHeader(http.StatusOK)
	w.Write(convertedBytes)

	log.Printf("Preview conversion completed: %s", sanitizeFilename(header.Filename))
}

// sendError sends a JSON error response
func sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}
