package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/senthilnasa/payslip-renamer/internal/config"
	"github.com/senthilnasa/payslip-renamer/internal/processor"
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func Index(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("web/templates/index.html")
	if err != nil {
		http.Error(w, "Failed to load page", http.StatusInternalServerError)
		log.Printf("Error loading index.html: %v", err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func Process(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if err := r.ParseMultipartForm(cfg.MaxUploadSize); err != nil {
			http.Error(w, "File too large", http.StatusBadRequest)
			log.Printf("Parse form error: %v", err)
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "No file provided", http.StatusBadRequest)
			return
		}
		defer file.Close()

		if !isZipFile(header.Filename, file) {
			http.Error(w, "Invalid file type. Only ZIP files are accepted.", http.StatusBadRequest)
			return
		}

		if _, err := file.Seek(0, io.SeekStart); err != nil {
			http.Error(w, "Unable to process the uploaded ZIP", http.StatusInternalServerError)
			log.Printf("Failed to rewind upload: %v", err)
			return
		}

		tempDir, err := os.MkdirTemp("", "payslip-*")
		if err != nil {
			http.Error(w, "Unable to process the uploaded ZIP", http.StatusInternalServerError)
			log.Printf("Failed to create temp dir: %v", err)
			return
		}
		defer os.RemoveAll(tempDir)

		zipPath := filepath.Join(tempDir, "upload.zip")
		zipFile, err := os.Create(zipPath)
		if err != nil {
			http.Error(w, "Unable to process the uploaded ZIP", http.StatusInternalServerError)
			log.Printf("Failed to create ZIP file: %v", err)
			return
		}

		if _, err := io.Copy(zipFile, file); err != nil {
			zipFile.Close()
			http.Error(w, "Unable to process the uploaded ZIP", http.StatusInternalServerError)
			log.Printf("Failed to copy ZIP file: %v", err)
			return
		}
		zipFile.Close()

		log.Printf("Processing uploaded file: %s", header.Filename)
		startTime := time.Now()

		result, err := processor.ProcessZip(zipPath, tempDir)
		duration := time.Since(startTime)

		if err != nil {
			log.Printf("Processing error: %v (took %v)", err, duration)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)

			response := map[string]any{"error": err.Error()}
			if result != nil {
				response["totalPDFs"] = result.TotalPDFs
				response["renamed"] = result.SuccessCount
				response["failedFiles"] = result.FailedFiles
				response["duplicateIDs"] = result.DuplicateIDs
			}
			json.NewEncoder(w).Encode(response)
			return
		}

		outputData, err := os.ReadFile(result.OutputPath)
		if err != nil {
			http.Error(w, "Failed to read output file", http.StatusInternalServerError)
			log.Printf("Failed to read output ZIP: %v", err)
			return
		}

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", result.OutputFileName))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(outputData)))
		w.Write(outputData)

		log.Printf("Processing complete in %v: %d PDFs renamed, output: %s", duration, result.SuccessCount, result.OutputFileName)
	}
}

func isZipFile(filename string, file io.Reader) bool {
	if !isZipExtension(filename) {
		return false
	}

	buf := make([]byte, 4)
	if _, err := file.Read(buf); err != nil {
		return false
	}

	return buf[0] == 0x50 && buf[1] == 0x4B && buf[2] == 0x03 && buf[3] == 0x04
}

func isZipExtension(filename string) bool {
	ext := filepath.Ext(filename)
	return ext == ".zip" || ext == ".ZIP"
}
