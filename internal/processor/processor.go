package processor

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type ProcessResult struct {
	TotalPDFs      int
	SuccessCount   int
	FailedFiles    []FailedFile
	DuplicateIDs   []string
	OutputFileName string
	OutputPath     string
}

type FailedFile struct {
	Filename string
	Reason   string
}

func ProcessZip(zipPath string, tempDir string) (*ProcessResult, error) {
	result := &ProcessResult{
		FailedFiles:  []FailedFile{},
		DuplicateIDs: []string{},
	}

	log.Printf("Processing ZIP: %s", zipPath)

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open ZIP: %w", err)
	}
	defer reader.Close()

	payslipDir, pdfFiles, err := findPDFsInZip(reader)
	if err != nil {
		return nil, err
	}

	if len(pdfFiles) == 0 {
		return nil, fmt.Errorf("no PDF files found in Payslip directory")
	}

	result.TotalPDFs = len(pdfFiles)
	log.Printf("Found %d PDF files", result.TotalPDFs)

	extractDir := filepath.Join(tempDir, "extract")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create extraction directory: %w", err)
	}

	renamedFiles, failedFiles, duplicates := extractAndRenameFiles(reader, payslipDir, extractDir)

	result.SuccessCount = len(renamedFiles)
	result.FailedFiles = failedFiles
	result.DuplicateIDs = duplicates

	if len(duplicates) > 0 {
		log.Printf("Found duplicate employee IDs: %v", duplicates)
		return result, fmt.Errorf("duplicate employee IDs detected: %v", duplicates)
	}

	if len(renamedFiles) == 0 {
		return result, fmt.Errorf("no files could be successfully processed")
	}

	outputFileName := generateOutputFileName()
	outputPath := filepath.Join(tempDir, outputFileName)

	if err := createOutputZip(renamedFiles, outputPath); err != nil {
		return result, fmt.Errorf("failed to create output ZIP: %w", err)
	}

	result.OutputFileName = outputFileName
	result.OutputPath = outputPath

	log.Printf("Processing complete: %d renamed, %d failed", result.SuccessCount, len(result.FailedFiles))
	return result, nil
}

func findPDFsInZip(reader *zip.ReadCloser) (string, []*zip.File, error) {
	var payslipDir string
	var pdfFiles []*zip.File

	for _, file := range reader.File {
		parts := strings.Split(strings.ReplaceAll(file.Name, `\`, "/"), "/")

		if len(parts) > 0 && (parts[0] == "Payslip" || payslipDir == "Payslip") {
			payslipDir = "Payslip"

			if len(parts) >= 2 && !file.FileInfo().IsDir() {
				fileName := parts[len(parts)-1]
				if strings.EqualFold(filepath.Ext(fileName), ".pdf") {
					pdfFiles = append(pdfFiles, file)
				}
			}
		}
	}

	if payslipDir == "" {
		return "", nil, fmt.Errorf("Payslip directory not found in ZIP")
	}

	return payslipDir, pdfFiles, nil
}

func extractAndRenameFiles(reader *zip.ReadCloser, payslipDir string, extractDir string) (map[string]string, []FailedFile, []string) {
	renamedFiles := make(map[string]string)
	var failedFiles []FailedFile
	idMap := make(map[string]string)
	var duplicates []string

	for _, file := range reader.File {
		parts := strings.Split(strings.ReplaceAll(file.Name, `\`, "/"), "/")

		if len(parts) < 2 || parts[0] != payslipDir || file.FileInfo().IsDir() {
			continue
		}

		fileName := parts[len(parts)-1]
		if !strings.EqualFold(filepath.Ext(fileName), ".pdf") {
			continue
		}

		newName, err := extractEmployeeID(fileName)
		if err != nil {
			failedFiles = append(failedFiles, FailedFile{
				Filename: fileName,
				Reason:   err.Error(),
			})
			continue
		}

		if existing, exists := idMap[newName]; exists {
			if !slices.Contains(duplicates, newName) {
				duplicates = append(duplicates, newName)
				log.Printf("Duplicate ID %s: %s and %s", newName, existing, fileName)
			}
			continue
		}

		srcFile, err := file.Open()
		if err != nil {
			failedFiles = append(failedFiles, FailedFile{
				Filename: fileName,
				Reason:   "Failed to open file in ZIP",
			})
			continue
		}

		dstPath := filepath.Join(extractDir, newName)
		dstFile, err := os.Create(dstPath)
		if err != nil {
			srcFile.Close()
			failedFiles = append(failedFiles, FailedFile{
				Filename: fileName,
				Reason:   "Failed to create output file",
			})
			continue
		}

		_, err = io.Copy(dstFile, srcFile)
		srcFile.Close()
		dstFile.Close()

		if err != nil {
			failedFiles = append(failedFiles, FailedFile{
				Filename: fileName,
				Reason:   "Failed to copy file",
			})
			continue
		}

		renamedFiles[newName] = dstPath
		idMap[newName] = fileName
	}

	return renamedFiles, failedFiles, duplicates
}

func extractEmployeeID(filename string) (string, error) {
	openParen := strings.Index(filename, "(")
	if openParen == -1 {
		return "", fmt.Errorf("no opening parenthesis found")
	}

	closeParen := strings.Index(filename[openParen:], ")")
	if closeParen == -1 {
		return "", fmt.Errorf("no closing parenthesis found")
	}
	closeParen += openParen

	idLength := closeParen - openParen - 1
	if idLength < 6 {
		return "", fmt.Errorf("employee ID must contain 6 characters")
	}

	id := filename[openParen+1 : openParen+7]
	return id + ".pdf", nil
}

func createOutputZip(renamedFiles map[string]string, outputPath string) error {
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create ZIP file: %w", err)
	}
	defer outFile.Close()

	writer := zip.NewWriter(outFile)
	defer writer.Close()

	for filename, filepath := range renamedFiles {
		file, err := os.Open(filepath)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", filename, err)
		}

		w, err := writer.Create(filename)
		if err != nil {
			file.Close()
			return fmt.Errorf("failed to add file to ZIP: %w", err)
		}

		if _, err := io.Copy(w, file); err != nil {
			file.Close()
			return fmt.Errorf("failed to copy file data: %w", err)
		}
		file.Close()
	}

	return nil
}

func generateOutputFileName() string {
	now := time.Now()
	firstOfThisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	lastOfPrevMonth := firstOfThisMonth.AddDate(0, 0, -1)

	monthName := lastOfPrevMonth.Format("January")
	year := lastOfPrevMonth.Format("2006")

	return fmt.Sprintf("Payslip_Updated_%s%s.zip", monthName, year)
}
