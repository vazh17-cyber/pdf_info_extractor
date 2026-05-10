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
	"context"
	"encoding/json"
	"github.com/jackc/pgx/v5" // You'll need: go get github.com/jackc/pgx/v5
)

type ExtractionResponse struct {
	Content string `json:"content"`
	Status  string `json:"status"`
	File    string `json:"file"`
}

func saveToPostgres(filename, content string) error {
	// Database URL (Service name from docker-compose)
	connStr := "postgres://user:pass@localhost:5432/pdf_knowledge?sslmode=disable"
	conn, err := pgx.Connect(context.Background(), connStr)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())

	_, err = conn.Exec(context.Background(),
		"INSERT INTO pdf_storage (filename, markdown_content) VALUES ($1, $2)",
		filename, content)
	
	return err
}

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
			fmt.Printf("--- Success [%s] ---\n%s\n\n", f.Name(), content)
			// 1. Unmarshal JSON string into the struct
			var extraction ExtractionResponse
			err = json.Unmarshal([]byte(content), &extraction)
			if err != nil {
				log.Printf("JSON Error: %v", err)
				continue
			}

			// 2. Save the unmarshaled content to Postgres
			err = saveToPostgres(extraction.File, extraction.Content)
			if err != nil {
				log.Printf("DB Error for %s: %v", extraction.File, err)
			}
			
		}
	}
}