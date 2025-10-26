package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Setup routes
	mux := http.NewServeMux()

	// Health check endpoint (no auth needed)
	mux.HandleFunc("/ping", pingHandler)

	// SEO files (no auth needed)
	mux.HandleFunc("/robots.txt", robotsHandler)
	mux.HandleFunc("/sitemap.xml", sitemapHandler)

	// API documentation endpoints (no auth needed)
	mux.HandleFunc("/swagger.json", swaggerJSONHandler)
	mux.HandleFunc("/api-docs", swaggerUIHandler)

	// Image analysis endpoints (protected)
	mux.HandleFunc("/analyze", authMiddleware(analyzeHandler))
	mux.HandleFunc("/analyze-url", authMiddleware(analyzeURLHandler))

	// Image preview conversion endpoint (protected)
	mux.HandleFunc("/convert-preview", authMiddleware(convertPreviewHandler))

	// Serve static frontend files (protected)
	fs := http.FileServer(http.Dir("../frontend"))
	mux.Handle("/", authMiddleware(fs.ServeHTTP))

	// Configure server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      corsMiddleware(mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Check if auth is enabled
	authPassword := os.Getenv("AUTH_PASSWORD")
	if authPassword != "" {
		log.Printf("🔒 Authentication enabled")
	} else {
		log.Printf("⚠️  Authentication disabled (set AUTH_PASSWORD to enable)")
	}

	log.Printf("🚀 Server starting on http://localhost:%s\n", port)
	log.Printf("📚 API Documentation: http://localhost:%s/api-docs\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// robotsHandler serves the robots.txt file
func robotsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	http.ServeFile(w, r, "../frontend/robots.txt")
}

// sitemapHandler serves the sitemap.xml file
func sitemapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	http.ServeFile(w, r, "../frontend/sitemap.xml")
}

// swaggerJSONHandler serves the OpenAPI specification
func swaggerJSONHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	http.ServeFile(w, r, "swagger.json")
}

// swaggerUIHandler serves the Swagger UI interface
func swaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Nutritheous API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui.css">
    <style>
        body { margin: 0; padding: 0; }
        .topbar { display: none; }
    </style>
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5.10.0/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            const ui = SwaggerUIBundle({
                url: "/swagger.json",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout"
            });
            window.ui = ui;
        }
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// authMiddleware checks for basic authentication
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authPassword := os.Getenv("AUTH_PASSWORD")

		// If no password is set, allow access
		if authPassword == "" {
			next(w, r)
			return
		}

		// Check basic auth
		username, password, ok := r.BasicAuth()

		// Accept any username with the correct password
		if !ok || password != authPassword {
			w.Header().Set("WWW-Authenticate", `Basic realm="Nutritheous - Enter password"`)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("401 Unauthorized - Invalid credentials"))
			log.Printf("⚠️  Authentication failed from %s", r.RemoteAddr)
			return
		}

		log.Printf("✅ Authentication successful: %s", username)
		next(w, r)
	}
}

// CORS middleware to allow frontend requests
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
