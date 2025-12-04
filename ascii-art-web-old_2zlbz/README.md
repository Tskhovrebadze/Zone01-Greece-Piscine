# 🎨 ASCII Art Generator

## 📄 Description

The **ASCII Art Generator** is a web-based tool that converts user text input into stylized ASCII art. Users can enter text and choose from various predefined ASCII banner styles. The tool is implemented in Go (Golang) and supports different character-based representations. It includes robust error handling with custom error pages for HTTP status codes 400, 404, and 500.

### This project showcases:
- 🔤 **Dynamic ASCII art generation using banners**
- ⚙️ **Go web server implementation**
- ❌ **Error handling with custom error pages**
- 🌐 **Simple web interface for text input and ASCII art generation**

---

## 👩‍💻 Authors

- **Ani Tskhovrebadze**  
  *(Add additional contributors if applicable)*

---

## 🚀 Usage: How to Run

### 🛠 Installation and Setup

1. **Install Go**  
   Make sure Go is installed on your system. Follow the installation guide on the official [Go website](https://golang.org/doc/install).

2. **Clone the Repository**

    ##  bash
   git clone https://github.com/your-username/ascii-art-web.git
   cd ascii-art-web

Run the Project

 ##  bash
- Copy
- Edit
- go run main.go
This will start the server on http://localhost:8080. Open your web browser and navigate to this URL.
---
##  Web Interface
Visit http://localhost:8080 to access the homepage.

Input your text and select a banner style.

Click the Generate button to see the ASCII art.

Command Line Usage (Alternative)
You can also use curl:

## bash
Copy
Edit
- curl -X POST -d "text=Hello World&banner=standard" http://localhost:8080/ascii-art
Or use Postman to send a POST request with text and banner as form-data fields.

###🧠 Implementation Details
🔍 Algorithm
Input Processing

The user submits the text and selects a banner style.

The server processes the request and retrieves the appropriate banner file from the banners folder.

ASCII Art Generation

The banner file defines ASCII representations for characters (ASCII values 32–126).

Each character uses 8 lines to represent its shape.

For each character in the input, the tool fetches and assembles the matching 8-line blocks.

Server Architecture

Built using Go's net/http package.

Handles both GET (for rendering the homepage) and POST (for generating ASCII art) requests.

Uses Go’s templating engine for rendering HTML pages.

Error Handling

400 Bad Request: Invalid or missing text/banner input

404 Not Found: Triggered when the user accesses a route that doesn’t exist

500 Internal Server Error: Triggered when the server encounters issues like missing templates or banner files

Each error case is handled with a custom-designed HTML error page.

## 📁 Project Structure
plaintext
Copy
Edit
ascii-art-web/
- ├── banners/           # Banner files
- │   ├── standard.txt
- │   ├── shadow.txt
- │   └── thinkertoy.txt
- ├── templates/         # HTML templates
- │   ├── index.html
- │   └── error.html
- ├── main.go            # Go application entry point
- └── README.md          # Project documentation
## ❗ Error Handling Summary
- 404 Not Found ❗
Triggered when a user navigates to an undefined URL or path.

- 400 Bad Request ❗
Triggered when a required input (text or banner) is missing or invalid.

- 500 Internal Server Error ❗
Triggered by server-side issues such as missing templates or banner files.

Each error case is handled with a corresponding custom-designed HTML error page.

# 📜 License
This project is licensed under the MIT License. See the LICENSE file for full details.

```Conclusion✅ 
The ASCII Art Generator offers a fast and intuitive way to convert text into stylized ASCII art. Built with Go, it demonstrates simple server-side logic, dynamic content rendering, and custom error handling. A great starter project for web development with Golang.