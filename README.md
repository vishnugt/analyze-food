# 🍽️ Nutritheous - Food Nutrition Analyzer

A minimalist web application that analyzes food images and returns detailed nutritional information using AI vision technology.

**🌐 Live Site:** [https://analyze.food](https://analyze.food)

## 🆕 What's New

- **URL Support**: Analyze images directly from URLs without uploading
- **Mode Switcher**: Toggle between file upload and URL input
- **Makefile**: Quick commands for common tasks (`make run`, `make docker-up`, etc.)
- **Enhanced API**: Backend now accepts both file uploads and image URLs

## Features

- 📸 **Image Upload**: Drag-and-drop or browse to upload food images
- 🔗 **URL Support**: Analyze images directly from URLs (no download required)
- 🤖 **AI Analysis**: Powered by OpenAI GPT-4 Vision API
- 📊 **Nutritional Breakdown**: Get calories, macros, and micronutrients
- 🎨 **Clean UI**: Beautiful, responsive interface with mode switcher
- 🔒 **Privacy Focused**: No database, no user accounts, no data storage
- ⚡ **Fast**: Response time under 5 seconds

## Tech Stack

- **Backend**: Go
- **Frontend**: HTML5, CSS3, Vanilla JavaScript
- **AI**: OpenAI Vision API

## Prerequisites

### For Docker (Recommended)
- Docker and Docker Compose installed
- OpenAI API key with access to vision models

### For Local Development
- Go 1.21 or higher
- OpenAI API key with access to vision models

## Quick Start with Makefile

The easiest way to get started:

```bash
# Initial setup (creates .env and installs dependencies)
make setup

# Add your OPENAI_API_KEY to .env file
# Then start the server
make run
```

Open http://localhost:8080 in your browser!

### Available Make Commands

```bash
make help           # Show all available commands
make install        # Install Go dependencies
make run            # Run the application locally
make build          # Build the binary
make test           # Run tests
make fmt            # Format Go code
make clean          # Clean build artifacts

# Docker commands
make docker-up      # Start with Docker
make docker-down    # Stop Docker containers
make docker-logs    # View Docker logs
make docker-restart # Restart Docker containers

make status         # Check if server is running
```

## Manual Installation

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd nutritheous-core
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` and add your configuration:
   ```
   OPENAI_API_KEY=sk-your-api-key-here
   PORT=8080

   # Optional: Add password protection
   AUTH_PASSWORD=your-secure-password-here
   ```

3. **Install Go dependencies**
   ```bash
   make install
   # OR manually:
   cd backend && go mod download
   ```

## Running the Application

### Option 1: Using Makefile (Easiest)

```bash
# Run locally
make run

# Or with Docker
make docker-up
```

### Option 2: Using Docker Compose

1. **Start with Docker Compose**
   ```bash
   make docker-up
   # OR manually: docker-compose up -d
   ```

2. **Open your browser**
   ```
   http://localhost:8080
   ```

3. **Analyze food** - Upload an image OR enter an image URL!

4. **View logs** (optional)
   ```bash
   make docker-logs
   # OR manually: docker-compose logs -f
   ```

5. **Stop the application**
   ```bash
   make docker-down
   # OR manually: docker-compose down
   ```

### Option 3: Run Directly with Go

1. **Start the server**
   ```bash
   make run
   # OR manually: cd backend && go run .
   ```

2. **Open your browser**
   ```
   http://localhost:8080
   ```

3. **Analyze food** - Upload an image OR enter an image URL!

## API Endpoints

### Health Check
```bash
GET /ping
```
Returns server status.

### Analyze Image

The `/analyze` endpoint supports **two input methods**:

#### Method 1: Upload File
```bash
POST /analyze
Content-Type: multipart/form-data
```
- **Field name**: `image`
- **Accepts**: PNG, JPEG, HEIC, WebP, GIF, BMP (max 5MB)

**Example**:
```bash
curl -X POST http://localhost:8080/analyze \
  -F "image=@/path/to/food.jpg"
```

#### Method 2: Image URL (NEW!)
```bash
POST /analyze
Content-Type: application/json
```
- **Body**: `{"image_url": "https://example.com/food.jpg"}`
- **Note**: URL must be publicly accessible and point to a valid image

**Example**:
```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"image_url": "https://example.com/food.jpg"}'
```

**Benefits of URL method**:
- ⚡ Faster - no upload time
- 💾 No bandwidth usage on your server
- 🔗 Direct analysis from cloud storage, CDNs, etc.
- 🚀 OpenAI fetches the image directly

**Response** (same for both methods):
```json
{
  "description": "Grilled chicken salad with tomato and lettuce",
  "serving_size": "1 plate",
  "calories": 320,
  "protein_g": 25,
  "fat_g": 12,
  "saturated_fat_g": 3,
  "carbohydrates_g": 18,
  "fiber_g": 3,
  "sugar_g": 4,
  "sodium_mg": 450,
  "cholesterol_mg": 75,
  "ingredients": ["chicken", "lettuce", "tomato"],
  "allergens": [],
  "health_notes": "High in protein, moderate carbs",
  "confidence": 0.92
}
```

## Project Structure

```
nutritheous-core/
├── backend/
│   ├── main.go          # Server setup and routing
│   ├── handlers.go      # Request handlers and AI integration
│   ├── utils.go         # Utility functions
│   ├── swagger.json     # OpenAPI specification
│   ├── go.mod           # Go dependencies
│   └── go.sum           # Dependency checksums
├── frontend/
│   ├── index.html       # Main HTML structure
│   ├── style.css        # Styling
│   ├── script.js        # Client-side logic
│   ├── robots.txt       # Search engine crawl directives
│   └── sitemap.xml      # Site structure for SEO
├── Dockerfile           # Docker build configuration
├── docker-compose.yml   # Docker Compose setup
├── .dockerignore        # Docker ignore rules
├── .env.example         # Environment variable template
├── .gitignore           # Git ignore rules
└── README.md            # This file
```

## Features in Detail

### Image Input Methods

#### 1. File Upload
- **Supported formats**: JPEG, PNG, WebP, GIF, BMP, HEIC
- **HEIC conversion**: Automatic server-side conversion for preview
- **Size limit**: 5MB max
- **Validation**: File type checking and secure filename sanitization
- **Compression**: Automatic optimization to reduce API costs
- **Drag-and-drop**: Easy file selection

#### 2. URL Input (NEW!)
- **Direct URL analysis**: No download required on your server
- **Cloud storage support**: Works with S3, CDN, direct image links
- **Format validation**: Ensures URL is valid and accessible
- **Preview**: Image preview before analysis
- **Performance**: Faster than upload - OpenAI fetches directly

### Error Handling
- Invalid file format detection
- Size limit validation
- AI service error handling
- Timeout protection
- User-friendly error messages

### Logging
- Request metadata tracking
- AI response logging
- Error logging for debugging

## Security Features

- **Password Protection**: Optional HTTP Basic Auth to restrict access
- Input validation for all uploads
- Filename sanitization to prevent path traversal
- CORS middleware for safe cross-origin requests
- HTTPS recommended for production
- No persistent data storage

### Authentication

The app supports optional password protection using HTTP Basic Authentication:

1. **Enable Authentication**: Set `AUTH_PASSWORD` in your `.env` file
   ```
   AUTH_PASSWORD=your-secure-password-here
   ```

2. **Access the App**: When enabled, browsers will prompt for credentials
   - Username: Can be anything (e.g., "user" or "admin")
   - Password: The value you set in `AUTH_PASSWORD`

3. **Disable Authentication**: Leave `AUTH_PASSWORD` empty or remove it
   ```
   AUTH_PASSWORD=
   ```

Perfect for personal deployments where you want to keep the app private without setting up complex user management systems.

## Deployment

### Using Docker

#### Quick Start
```bash
# Make sure .env file exists with your OPENAI_API_KEY
# Ensure shared_network exists: docker network create shared_network

# Start with docker-compose
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

#### How It Works

The simplified Docker setup:
- **Uses base Go image** (`golang:1.21-alpine`) - no custom Dockerfile needed
- **Mounts your code** directly into the container
- **Runs `go run .`** automatically on startup
- **Hot reload ready** - edit code and restart container to see changes

**Features:**
- Automatic restarts
- Health checks every 30s
- Resource limits (512MB RAM, 1 CPU)
- Go module caching (faster restarts)
- Logging with rotation
- **Shared network integration** for reverse proxy

**Environment Variables:**
All variables from `.env` are supported:
- `OPENAI_API_KEY` (required)
- `PORT` (optional, defaults to 8080)
- `AUTH_PASSWORD` (optional)

#### Using with Nginx Proxy Manager / Reverse Proxy

The docker-compose file is pre-configured to work with reverse proxies using a shared network:

1. **Create the shared network** (if it doesn't exist):
   ```bash
   docker network create shared_network
   ```

2. **Start the application**:
   ```bash
   docker-compose up -d
   ```

3. **Configure in Nginx Proxy Manager** (or your reverse proxy):
   - **Scheme**: `http`
   - **Forward Hostname/IP**: `nutritheous-app`
   - **Forward Port**: `8080`
   - **Enable** "Cache Assets", "Block Common Exploits", "Websockets Support"
   - **Add your domain** and SSL certificate

4. **Access via your domain**:
   ```
   https://your-domain.com
   ```

**Network Configuration:**
- Container is on the `shared_network` (external)
- Only accessible through the shared network (secure)
- No ports exposed to host machine by default

**Alternative Network Names:**
If your setup uses a different network name, update the `networks` section in `docker-compose.yml`:
```yaml
networks:
  your-network-name:
    external: true
```

### Platform Deployment
The application can be deployed to:
- Fly.io
- Render
- Railway
- Heroku
- Any platform supporting Go applications

**Environment Variables to Set**:
- `OPENAI_API_KEY`: Your OpenAI API key (required)
- `PORT`: Server port (optional, defaults to 8080)
- `AUTH_PASSWORD`: Password protection (optional, recommended for public deployments)

## Performance

- Response time: < 5 seconds for standard images
- Lightweight: Single instance deployment
- Scalable: Stateless design allows horizontal scaling

## Development

### Run in development mode
```bash
make dev
# OR manually: cd backend && go run .
```

### Build for production
```bash
make build
# Output: ./nutritheous-core
./nutritheous-core

# OR manually:
cd backend
go build -o ../nutritheous-core
```

### Run tests
```bash
make test
# OR manually: cd backend && go test ./...
```

### Format code
```bash
make fmt
```

### Clean build artifacts
```bash
make clean
```

### Check server status
```bash
make status
# Checks if the server is responding at http://localhost:8080/ping
```

## API Costs

This application uses OpenAI's GPT-4 Vision API. Costs depend on:
- Image size and resolution
- Number of requests
- OpenAI pricing (check their latest rates)

Estimated cost: ~$0.01-0.03 per image analysis

## API Documentation

Interactive API documentation is available at:
```
http://localhost:8080/api-docs
```

View the OpenAPI specification:
```
http://localhost:8080/swagger.json
```

## Limitations

- Maximum image size: 5MB
- Requires active internet connection
- Depends on OpenAI API availability
- Nutritional estimates may vary in accuracy
- HEIC conversion requires macOS `sips` tool (available in Docker image)

## Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

## License

MIT License - See LICENSE file for details

## Acknowledgments

- OpenAI for the Vision API
- Go community for excellent libraries
- Everyone who contributed to this project

## Support

For issues and questions:
- Open an issue on GitHub
- Check existing documentation
- Review OpenAI API status if experiencing issues

---