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
│   ├── go.mod           # Go dependencies
│   └── go.sum           # Dependency checksums
├── frontend/
│   ├── index.html       # Main HTML structure
│   ├── style.css        # Styling
│   └── script.js        # Client-side logic
├── config/
│   └── env.example      # Environment variable template
├── .env.example         # Root env template
├── .gitignore           # Git ignore rules
└── README.md            # This file
```

## Features in Detail

### Image Validation
- File type checking (PNG/JPEG only)
- Size limit enforcement (5MB max)
- Secure filename sanitization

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

### Using Docker (Coming Soon)
A Dockerfile will be provided for easy containerization.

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

## Limitations

- Maximum image size: 5MB
- Supported formats: PNG, JPEG only
- Requires active internet connection
- Depends on OpenAI API availability
- Nutritional estimates may vary in accuracy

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
