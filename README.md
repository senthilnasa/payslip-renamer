# Payslip ZIP Renamer

A production-ready Go web application that automates the renaming and processing of payslip PDFs within ZIP files.

## Overview

This application replaces a legacy PowerShell workflow with a modern, containerized Go backend. Users can:

1. Upload a ZIP file containing payslip PDFs
2. Automatically rename each PDF based on the embedded employee ID
3. Generate a new ZIP file with renamed PDFs
4. Download the processed ZIP directly

The application runs entirely within Docker, requiring only Docker and Docker Compose to deploy.

## Features

- **Automated PDF Renaming**: Extracts employee IDs from filenames and renames PDFs accordingly
- **Drag & Drop Upload**: User-friendly web interface with drag-and-drop support
- **Error Handling**: Detailed error reporting for invalid files or duplicate IDs
- **Security**: ZIP path traversal protection, file type validation, size limits
- **Production-Ready**: Docker containerization, health checks, logging, graceful shutdown

## Requirements

- Docker
- Docker Compose

No Go installation is required to run the application with Docker.

## Quick Start

### Run with Docker Compose

```bash
docker compose up --build
```

The application will be available at:

```
http://localhost:8099
```

### Configuration

Environment variables can be configured in `docker-compose.yml`:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8099 | Server port |
| `MAX_UPLOAD_SIZE` | 524288000 | Maximum upload size in bytes (500 MB) |
| `MAX_PROCESSING_TIME` | 300 | Maximum processing time in seconds (5 minutes) |

### Example

**Input ZIP structure:**

```
payslip.zip
└── Payslip/
    ├── John Smith (123456).pdf
    ├── David Kumar (234567).pdf
    └── Ravi Patel (345678).pdf
```

**Output ZIP:**

```
Payslip_Updated_August2026.zip
├── 123456.pdf
├── 234567.pdf
└── 345678.pdf
```

If the current date is September 2, 2026, the output file will be named `Payslip_Updated_August2026.zip`.

## File Naming Logic

The application extracts the employee ID from each PDF filename using this logic:

```
Filename: Employee Name (123456).pdf
          ↓
          Find first "(" 
          Take next 6 characters
          ↓
Output:   123456.pdf
```

### Valid Examples

- `John Smith (123456).pdf` → `123456.pdf`
- `Employee (ABCDEF).pdf` → `ABCDEF.pdf`

### Invalid Examples

- `John Smith.pdf` — No parenthesis (error)
- `Employee (123).pdf` — Only 3 characters (error)
- `Employee ().pdf` — No ID (error)

## API Reference

### Health Check

```http
GET /health
```

Response:

```json
{
  "status": "ok"
}
```

### Process Payslips

```http
POST /api/process
Content-Type: multipart/form-data

file: <ZIP file>
```

**Response on success:**

- Status: 200 OK
- Content-Type: application/zip
- Returns the processed ZIP file for download

**Response on error:**

- Status: 400 Bad Request
- Content-Type: application/json

Example error response:

```json
{
  "error": "Duplicate employee IDs detected",
  "totalPDFs": 125,
  "renamed": 123,
  "failedFiles": [
    {
      "Filename": "employee_test.pdf",
      "Reason": "no opening parenthesis found"
    }
  ],
  "duplicateIDs": ["123456"]
}
```

## Project Structure

```
payslip-renamer/
├── cmd/server/
│   └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration and environment variables
│   ├── handler/
│   │   └── handler.go       # HTTP handlers
│   └── processor/
│       ├── processor.go     # ZIP processing logic
│       └── processor_test.go # Unit tests
├── web/templates/
│   └── index.html           # Web UI
├── go.mod                   # Go module definition
├── Dockerfile               # Multi-stage Docker build
├── docker-compose.yml       # Docker Compose configuration
└── README.md                # This file
```

## Testing

### Run Tests

```bash
go test ./...
```

### Test Coverage

The application includes unit tests for:

- **Month Calculation**: Verifies correct previous month calculation, including year rollover
- **Filename Extraction**: Tests valid and invalid employee ID extraction
- **Duplicate Detection**: Ensures duplicate IDs are detected
- **ZIP Processing**: Validates PDF extraction and renaming

Example test results:

```
=== RUN   TestExtractEmployeeID
--- PASS: TestExtractEmployeeID (0.00s)
=== RUN   TestMonthCalculation
--- PASS: TestMonthCalculation (0.00s)
=== RUN   TestGenerateOutputFileName
--- PASS: TestGenerateOutputFileName (0.00s)
=== RUN   TestDuplicateDetection
--- PASS: TestDuplicateDetection (0.00s)
```

## Security

### Implemented Protections

- **ZIP Path Traversal**: Validates all ZIP entry paths
- **File Type Validation**: Checks both filename extension and file signature (PK magic bytes)
- **Upload Size Limits**: Configurable maximum upload size
- **Temporary File Cleanup**: All temporary files deleted after processing
- **Non-Root User**: Docker container runs as unprivileged user
- **Error Isolation**: Technical errors logged server-side, user-friendly messages returned

## Building from Source

If you want to build without Docker:

```bash
go build -o payslip-renamer ./cmd/server
```

Then run:

```bash
./payslip-renamer
```

The application expects the `web/templates/index.html` file to exist.

## Troubleshooting

### "The uploaded ZIP does not contain a Payslip folder"

**Cause**: The ZIP file must have a top-level `Payslip/` directory containing the PDFs.

**Solution**: Ensure your ZIP structure matches:

```
Payslip/
├── Employee Name (ID).pdf
```

### "No PDF files were found"

**Cause**: The Payslip directory contains no `.pdf` or `.PDF` files.

**Solution**: Check that all payslip files are PDF format and in the Payslip directory.

### "Duplicate employee IDs detected"

**Cause**: Two or more files have the same employee ID.

**Example**: Both `Employee A (123456).pdf` and `Employee B (123456).pdf` have ID `123456`.

**Solution**: Verify employee IDs are unique and re-upload the corrected ZIP.

### "Could not find '(' in filename"

**Cause**: A PDF filename doesn't contain an opening parenthesis.

**Solution**: Ensure all filenames follow the format: `Name (ID).pdf`

### "Employee ID must contain 6 characters"

**Cause**: The ID within the parenthesis is not exactly 6 characters.

**Example**: `Employee (123).pdf` has only 3 characters.

**Solution**: Pad the ID to 6 characters or ensure the source data is correct.

## Performance

The application is optimized to handle large numbers of PDFs:

- Streams files instead of loading them entirely into memory
- Uses temporary disk storage for large uploads
- Efficient ZIP creation
- Suitable for processing hundreds or thousands of PDFs

## Logging

The application logs important events:

- Application startup and configuration
- File uploads (filename only, not content)
- Processing start and completion times
- Number of files processed
- Any processing errors

Sensitive information (payslip contents, PDF data) is never logged.

## License

Internal use only.
