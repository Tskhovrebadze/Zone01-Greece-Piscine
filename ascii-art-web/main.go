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

//update 
// ASCII Art generator
func generateASCIIArt(text, banner string) string {
	bannerFile := fmt.Sprintf("banners/%s.txt", banner)
	file, err := os.Open(bannerFile)
	if err != nil {
		return fmt.Sprintf("Error loading banner: %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lines := []string{}
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return fmt.Sprintf("Error reading banner file: %s", err)
	}

	var result strings.Builder
	// Text may have multiple lines now
	inputLines := strings.Split(text, "\n")
	for _, line := range inputLines {
		textLines := make([]string, 8) // Each line of ASCII text
		for _, char := range line {
			if char < 32 || char > 126 {
				continue
			}
			// offset := 1 + int(char-32)*9
			offset := int(char-32) * 9
			for i := 0; i < 8; i++ {
				if offset+i < len(lines) {
					textLines[i] += lines[offset+i]
				}
			}
		}
		for _, tl := range textLines {
			result.WriteString(tl + "\n")
		}
	}

	return result.String()
}

// Render error page
func renderError(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	tmpl, err := template.ParseFiles("templates/error.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("%d %s", code, message), code)
		return
	}
	tmpl.Execute(w, struct {
		Code    int
		Message string
	}{
		Code:    code,
		Message: message,
	})
}

// Home page handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound, "Page not found")
		return
	}
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template not found")
		log.Println("Template parse error:", err)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template execution failed")
		log.Println("Template execution error:", err)
	}
}

// ASCII Art handler (POST)
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" || banner == "" {
		renderError(w, http.StatusBadRequest, "Text or banner is missing")
		return
	}

	// ჩანაცვლება: '/n' და '\\n' ნამდვილ ახალ ხაზებზე
	text = strings.ReplaceAll(text, "/n", "\n")
	text = strings.ReplaceAll(text, "\\n", "\n")

	asciiArt := generateASCIIArt(text, banner) // if we comment this line, we get 500 error

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template not found")
		log.Println("Template parse error:", err)
		return
	}
	err = tmpl.Execute(w, struct{ Art string }{Art: asciiArt})
	if err != nil {
		renderError(w, http.StatusInternalServerError, "Template execution failed")
		log.Println("Template execution error:", err)
	}
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", asciiArtHandler)

	log.Println("Server started on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Server error:", err)
	}
}
