# Payslip ZIP Renamer - Getting Started

## Project Overview

Complete production-ready Go + Docker web application for automating payslip PDF processing. Upload a ZIP file, rename PDFs based on employee IDs, download the processed result.

## Project Structure

```
payroll_split/
├── cmd/server/
│   └── main.go                 # Application entry point, HTTP server setup
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration & environment variables
│   ├── handler/
│   │   └── handler.go          # HTTP request handlers (upload, health check)
│   └── processor/
│       ├── processor.go        # ZIP processing, PDF renaming logic
│       └── processor_test.go   # Comprehensive unit tests
├── web/
│   └── templates/
│       └── index.html          # Modern responsive web UI
├── go.mod                      # Go module definition
├── Dockerfile                  # Multi-stage Docker build (golang:1.22 → alpine:3.20)
├── docker-compose.yml          # Docker Compose orchestration
├── README.md                   # Complete documentation
└── GETTING_STARTED.md          # This file
```

## Quick Start

### Prerequisites

- Docker
- Docker Compose

### Run the Application

```bash
cd c:\Development\payroll_split
docker compose up --build
```

The application will be available at:

```
http://localhost:8099
```

### Stop the Application

```bash
docker compose down
```

## Features Implemented

✅ **Automated PDF Renaming**
- Extracts employee ID from filename format: `Name (ID).pdf`
- Renames to: `ID.pdf`
- Validates exactly 6-character IDs

✅ **Web UI**
- Drag & drop file upload
- File picker
- Real-time file info display
- Progress indicator during processing
- Detailed error reporting
- Auto-download on success

✅ **Security**
- ZIP path traversal protection
- File type validation (magic bytes: PK signature)
- Configurable upload size limit (default 500MB)
- Temporary file cleanup (even on errors)
- Non-root container user
- No sensitive data logged

✅ **Error Handling**
- Invalid filenames (missing parenthesis)
- Insufficient ID length (< 6 characters)
- Duplicate employee IDs (stops processing)
- Missing Payslip directory
- User-friendly error messages

✅ **Output Processing**
- Previous month + year calculation
- Handles January → December rollover
- Creates ZIP with renamed PDFs only
- Automatic browser download

✅ **Testing**
- Month calculation (year rollover)
- Filename extraction (valid & invalid)
- Duplicate ID detection
- ZIP processing
- Security validation

## API Endpoints

### Health Check

```bash
curl http://localhost:8099/health
```

Response:
```json
{"status": "ok"}
```

### Process Payslips

```bash
curl -X POST -F "file=@payslip.zip" http://localhost:8099/api/process
```

**Success (200)**
- Returns: Binary ZIP file (application/zip)
- Headers: Content-Disposition with filename

**Error (400)**
- Returns: JSON with error details, file counts, failed files list

## Configuration

Environment variables in `docker-compose.yml`:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | 8099 | Server port |
| `MAX_UPLOAD_SIZE` | 524288000 | Max upload (bytes) - 500MB |
| `MAX_PROCESSING_TIME` | 300 | Processing timeout (seconds) |

## Example Workflow

### Input

File: `payslip.zip` containing:
```
Payslip/
├── John Smith (123456).pdf
├── Alice Johnson (234567).pdf
├── Bob Kumar (345678).pdf
└── Carol Davis (456789).pdf
```

Current date: **September 2, 2026**

### Processing

1. Upload ZIP to http://localhost:8099
2. Server extracts PDFs from `Payslip/` directory
3. Renames each PDF by extracting employee ID
4. Detects previous month: **August 2026**
5. Creates output ZIP: `Payslip_Updated_August2026.zip`
6. Returns ZIP for download

### Output

File: `Payslip_Updated_August2026.zip` containing:
```
123456.pdf
234567.pdf
345678.pdf
456789.pdf
```

## Running Tests

```bash
cd c:\Development\payroll_split
go test ./... -v
```

### Test Coverage

- ✅ Employee ID extraction (valid & invalid formats)
- ✅ Month calculation (including year rollover)
- ✅ Output filename generation
- ✅ Duplicate ID detection
- ✅ Invalid filename handling

## Docker Details

### Multi-Stage Build

**Stage 1: Builder (golang:1.22-alpine)**
- Compiles Go binary with CGO disabled
- Result: Lightweight Linux binary

**Stage 2: Runtime (alpine:3.20)**
- Copies binary & web templates
- Creates non-root `appuser` (uid 1000)
- Exposes port 8099
- Health check enabled

### Health Check

```bash
docker ps  # Shows health status
```

Checks: `GET /health` every 30s with 5s timeout

### Container Logging

```bash
docker compose logs -f payslip-renamer
```

Logs:
- Application startup
- File uploads (filename only)
- Processing results
- Errors (user-friendly messages)

## Troubleshooting

### "Port 8099 already in use"

```bash
docker compose down  # Stop existing containers
docker compose up    # Start fresh
```

### "Payslip directory not found"

ZIP must have this structure:
```
Payslip/
├── Employee (ID).pdf
```

### "Duplicate employee IDs detected"

Two or more files share the same ID (e.g., `123456`). Verify source data and re-upload.

### "Employee ID must contain 6 characters"

Filename format issue. Ensure: `Name (XXXXXX).pdf` where X is any character.

## Build from Source (Optional)

Without Docker:

```bash
cd c:\Development\payroll_split
go build -o payslip-renamer ./cmd/server
./payslip-renamer
```

Requires:
- Go 1.22+
- `web/templates/index.html` in working directory

## Implementation Highlights

### File Processing

- Streams files (no full-memory load)
- Uses temp directories (/tmp or system temp)
- Automatic cleanup on error
- Validates all ZIP paths

### UI/UX

- Responsive design (mobile-friendly)
- Drag & drop support
- Real-time feedback
- Clear error messages
- No page refresh needed

### Code Quality

- Standard library only (no external deps)
- Clean separation of concerns
- Comprehensive error handling
- Structured logging
- Unit test coverage

## Next Steps

1. Start application: `docker compose up --build`
2. Open browser: http://localhost:8099
3. Upload sample ZIP file with PDFs
4. Verify output ZIP is generated and downloads
5. Check logs: `docker compose logs`

Enjoy automated payslip processing! 🎉
