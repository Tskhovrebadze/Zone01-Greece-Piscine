package main

import (
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
)

// ASCII Art generator
// This function generates ASCII art from a given text and banner
func generateASCIIArt(text, banner string) string {
	// Open the banner file (e.g., banners/standard.txt)
	bannerFile := fmt.Sprintf("banners/%s.txt", banner)

	file, err := os.Open(bannerFile)
	if err != nil {
		return fmt.Sprintf("Error loading banner: %s", err)
	}
	defer file.Close()

	// Read the banner file line by line
	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// Handle any reading errors
	if err := scanner.Err(); err != nil {
		return fmt.Sprintf("Error reading banner file: %s", err)
	}

	// Generate the ASCII art output
	var result strings.Builder
	textLines := make([]string, 8) // ASCII art is typically 8 lines tall

	// Loop through each character in the text
	for _, char := range text {
		// Skip non-printable characters (ASCII range 32-126)
		if char < 32 || char > 126 {
			continue
		}

		// Calculate the offset for each character in the banner
		offset := 1 + int(char-32)*9 // Each character occupies 9 lines in the banner file
		for i := 0; i < 8; i++ {
			if offset+i < len(lines) {
				// Append the corresponding line for this character to the textLines array
				textLines[i] += lines[offset+i]
			}
		}
	}

	// Join all the text lines into the final result
	for _, line := range textLines {
		result.WriteString(line + "\n")
	}

	return result.String()
}

// Render a custom error page with the provided code and message
func renderError(w http.ResponseWriter, code int, message string) {
	// Set the HTTP response status code
	w.WriteHeader(code)

	// Parse and execute the error template
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		// If template parsing fails, send a default error response
		http.Error(w, fmt.Sprintf("%d %s", code, message), code)
		return
	}

	// Execute the error template with the given code and message
	tmpl.Execute(w, struct {
		Code    int
		Message string
	}{
		Code:    code,
		Message: message,
	})
}

// Home page handler (GET request)
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// If the URL path is not "/", return a 404 error
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Page not found")
		return
	}

	// If the request method is not GET, return a 405 error
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse and execute the main page template (index.html)
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template not found")
		log.Println("Template parse error:", err)
		return
	}

	// Execute the template without any dynamic data
	err = tmpl.Execute(w, nil)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template execution failed")
		log.Println("Template execution error:", err)
		return
	}
}

// ASCII Art generation handler (POST request)
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// If the request method is not POST, return a 405 error
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get the form values for text and banner
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// If either the text or banner is missing, return a 400 error
	if text == "" || banner == "" {
		renderError(w, http.StatusBadRequest, "Text or banner is missing")
		return
	}

	// Generate the ASCII art from the text and banner
	asciiArt := generateASCIIArt(text, banner)

	// Parse and execute the template to display the ASCII art
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template not found")
		log.Println("Template parse error:", err)
		return
	}

	// Execute the template with the ASCII art as dynamic data
	err = tmpl.Execute(w, struct{ Art string }{Art: asciiArt})
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template execution failed")
		log.Println("Template execution error:", err)
		return
	}
}

// Main entry point of the program
func main() {
	// Set up the routes
	http.HandleFunc("/", homeHandler)          // Home page route (GET /)
	http.HandleFunc("/ascii-art", asciiArtHandler) // ASCII art generation route (POST /ascii-art)

	// Start the server on port 8080
	log.Println("Server started on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server error:", err)
	}
}
