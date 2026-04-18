// main.go
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func sendToEngine(filePath string, url string) (string, error) {
	file, _ := os.Open(filePath)
	defer file.Close()

	// Prepare multipart request
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", filepath.Base(filePath))
	io.Copy(part, file)
	writer.Close()

	// Send to Python Extraction Service
	req, _ := http.NewRequest("POST", url, body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	resBody, _ := io.ReadAll(resp.Body)
	return string(resBody), nil
}

func main() {
	inputDir := "/pdfs"
	engineURL := "http://localhost:8000/extract" // Shared network in Pod

	files, _ := os.ReadDir(inputDir)
	for _, f := range files {
		if filepath.Ext(f.Name()) == ".pdf" {
			path := filepath.Join(inputDir, f.Name())
			log.Printf("Processing: %s", f.Name())
			
			content, err := sendToEngine(path, engineURL)
			if err != nil {
				log.Printf("Error processing %s: %v", f.Name(), err)
				continue
			}
			
			// For testing: print first 100 chars of extracted Markdown
			fmt.Printf("--- Success [%s] ---\n%s\n\n", f.Name(), content[:100])
		}
	}
}