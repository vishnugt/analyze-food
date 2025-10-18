# Changelog

All notable changes to the Nutritheous project will be documented in this file.

## [2.0.0] - 2025-10-18

### Added
- **URL-based Image Analysis**: Users can now analyze food images by providing a URL instead of uploading files
  - Frontend mode switcher to toggle between "Upload File" and "Enter URL"
  - Backend support for both `multipart/form-data` (file upload) and `application/json` (URL input)
  - Direct URL passing to OpenAI API (no server-side image download)
  - URL validation on both frontend and backend
  
- **Makefile**: Convenient commands for common tasks
  - `make help` - Show all available commands
  - `make setup` - Initial project setup
  - `make run` - Run the application locally
  - `make build` - Build production binary
  - `make test` - Run tests
  - `make fmt` - Format Go code
  - `make clean` - Clean build artifacts
  - `make docker-up/down/logs/restart` - Docker management
  - `make status` - Check server health

### Changed
- **API Version**: Bumped to 2.0.0
- **Swagger Documentation**: Updated to include URL-based analysis endpoint
- **README**: Comprehensive updates with:
  - Quick start guide using Makefile
  - URL feature documentation
  - API endpoint examples for both methods
  - Enhanced feature descriptions

### Technical Details

#### Frontend Changes
- `frontend/index.html`: Added mode switcher and URL input field
- `frontend/style.css`: Styled mode switcher and URL input components
- `frontend/script.js`: 
  - Dual input mode logic (file/URL)
  - URL validation and preview
  - Conditional API request formatting

#### Backend Changes
- `backend/handlers.go`:
  - `analyzeHandler()`: Routes requests based on Content-Type
  - `handleURLAnalysis()`: New function for URL-based requests
  - `handleFileAnalysis()`: Refactored from original analyzeHandler
  - `analyzeImageWithURL()`: New function for direct URL-to-OpenAI processing
  
- `backend/utils.go`:
  - `isValidURL()`: URL validation helper
  - `getAnalysisPrompt()`: Extracted shared AI prompt

- `backend/swagger.json`: Updated API documentation

#### Benefits
- ⚡ **Faster**: No upload time for URL-based analysis
- 💾 **Efficient**: Zero bandwidth usage on server for URL mode
- 🔗 **Flexible**: Works with cloud storage, CDNs, direct links
- 🚀 **Scalable**: OpenAI fetches images directly
- 🔄 **Backward Compatible**: File upload still works as before

### Migration Notes
- No breaking changes for existing file upload functionality
- New URL endpoint is additive - all existing integrations continue to work
- Optional: Update client applications to use URL mode for better performance

