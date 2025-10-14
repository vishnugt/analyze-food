# 🍽️ Nutritheous - Food Nutrition Analyzer

A minimalist web application that analyzes food images and returns detailed nutritional information using AI vision technology.

## Features

- 📸 **Image Upload**: Drag-and-drop or browse to upload food images
- 🤖 **AI Analysis**: Powered by OpenAI GPT-4 Vision API
- 📊 **Nutritional Breakdown**: Get calories, macros, and micronutrients
- 🎨 **Clean UI**: Beautiful, responsive interface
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

## Installation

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
   cd backend
   go mod download
   ```

## Running the Application

### Option 1: Using Docker (Recommended)

1. **Start with Docker Compose**
   ```bash
   docker-compose up -d
   ```

2. **Open your browser**
   ```
   http://localhost:8080
   ```

3. **Upload a food image** and get instant nutritional analysis!

4. **View logs** (optional)
   ```bash
   docker-compose logs -f
   ```

5. **Stop the application**
   ```bash
   docker-compose down
   ```

### Option 2: Run Directly with Go

1. **Start the server**
   ```bash
   cd backend
   go run .
   ```

2. **Open your browser**
   ```
   http://localhost:8080
   ```

3. **Upload a food image** and get instant nutritional analysis!

## API Endpoints

### Health Check
```bash
GET /ping
```
Returns server status.

### Analyze Image
```bash
POST /analyze
```
- **Content-Type**: `multipart/form-data`
- **Field name**: `image`
- **Accepts**: PNG, JPEG (max 5MB)

**Response**:
```json
{
  "description": "Grilled chicken salad with tomato and lettuce",
  "calories": 320,
  "protein_g": 25,
  "fat_g": 12,
  "carbohydrates_g": 18,
  "fiber_g": 3,
  "sugar_g": 4,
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
│   └── script.js        # Client-side logic
├── config/
│   └── env.example      # Environment variable template
├── Dockerfile           # Docker build configuration
├── docker-compose.yml   # Docker Compose setup
├── .dockerignore        # Docker ignore rules
├── .env.example         # Root env template
├── .gitignore           # Git ignore rules
└── README.md            # This file
```

## Features in Detail

### Image Support
- **Supported formats**: JPEG, PNG, WebP, GIF, BMP, HEIC
- **HEIC conversion**: Automatic server-side conversion for preview
- **Size limit**: 5MB max
- **Validation**: File type checking and secure filename sanitization
- **Compression**: Automatic optimization to reduce API costs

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
cd backend
go run .
```

### Build for production
```bash
cd backend
go build -o nutritheous-core
./nutritheous-core
```

### Run tests (when available)
```bash
cd backend
go test ./...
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

**Made with ❤️ for healthy living**
