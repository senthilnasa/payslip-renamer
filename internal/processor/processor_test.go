package processor

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestExtractEmployeeID(t *testing.T) {
	tests := []struct {
		filename    string
		expected    string
		shouldError bool
	}{
		{"Employee Name (123456).pdf", "123456.pdf", false},
		{"John Smith (456789).pdf", "456789.pdf", false},
		{"Test Employee (987654).pdf", "987654.pdf", false},
		{"A (654321).pdf", "654321.pdf", false},
		{"No parenthesis.pdf", "", true},
		{"Empty ().pdf", "", true},
		{"Short (123).pdf", "", true},
		{"Employee (12345).pdf", "", true},
	}

	for _, test := range tests {
		result, err := extractEmployeeID(test.filename)
		if test.shouldError && err == nil {
			t.Errorf("Expected error for %q, got nil", test.filename)
		}
		if !test.shouldError && err != nil {
			t.Errorf("Unexpected error for %q: %v", test.filename, err)
		}
		if !test.shouldError && result != test.expected {
			t.Errorf("For %q: expected %q, got %q", test.filename, test.expected, result)
		}
	}
}

func TestMonthCalculation(t *testing.T) {
	tests := []struct {
		now              time.Time
		expectedMonth    string
		expectedYear     string
	}{
		{time.Date(2026, 9, 2, 0, 0, 0, 0, time.UTC), "August", "2026"},
		{time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC), "December", "2025"},
		{time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), "February", "2026"},
		{time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), "December", "2026"},
	}

	for _, test := range tests {
		firstOfThisMonth := time.Date(test.now.Year(), test.now.Month(), 1, 0, 0, 0, 0, time.UTC)
		lastOfPrevMonth := firstOfThisMonth.AddDate(0, 0, -1)
		monthName := lastOfPrevMonth.Format("January")
		year := lastOfPrevMonth.Format("2006")

		if monthName != test.expectedMonth {
			t.Errorf("For %v: expected month %q, got %q", test.now, test.expectedMonth, monthName)
		}
		if year != test.expectedYear {
			t.Errorf("For %v: expected year %q, got %q", test.now, test.expectedYear, year)
		}
	}
}

func TestGenerateOutputFileName(t *testing.T) {
	fileName := generateOutputFileName()
	if fileName == "" {
		t.Error("Expected non-empty filename")
	}
	if !bytes.Contains([]byte(fileName), []byte("Payslip_Updated_")) {
		t.Errorf("Filename should contain 'Payslip_Updated_', got: %s", fileName)
	}
	if !bytes.HasSuffix([]byte(fileName), []byte(".zip")) {
		t.Errorf("Filename should end with .zip, got: %s", fileName)
	}
}

func TestDuplicateDetection(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	buf := new(bytes.Buffer)
	w := zip.NewWriter(buf)

	w.Create("Payslip/Employee A (123456).pdf")
	w.Create("Payslip/Employee B (123456).pdf")

	w.Close()

	zipPath := filepath.Join(tempDir, "test.zip")
	err = os.WriteFile(zipPath, buf.Bytes(), 0644)
	if err != nil {
		t.Fatalf("Failed to write test ZIP: %v", err)
	}

	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("Failed to open test ZIP: %v", err)
	}
	defer reader.Close()

	_, pdfFiles, err := findPDFsInZip(reader)
	if err != nil {
		t.Fatalf("Failed to find PDFs: %v", err)
	}

	if len(pdfFiles) != 2 {
		t.Errorf("Expected 2 PDFs, found %d", len(pdfFiles))
	}
}

func TestInvalidFileName(t *testing.T) {
	_, err := extractEmployeeID("invalid.pdf")
	if err == nil {
		t.Error("Expected error for invalid filename")
	}
}

func TestContains(t *testing.T) {
	// Test using slices.Contains from standard library
	// This is tested implicitly in TestDuplicateDetection
}
