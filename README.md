# Audio Merge API

A Go-based HTTP API that receives audio files, merges two tracks into one output, and returns a downloadable result. The service uses FFmpeg for audio processing and runs in Docker for reproducibility.

## Features

- **POST /merge**: Merge two audio files into one output
- Support for multiple output formats (MP3, WAV, AAC, M4A, FLAC)
- Audio mixing using FFmpeg's `amix` filter
- Configurable duration handling (shortest or longest)
- Docker-based deployment
- Structured logging
- File download endpoint

## Architecture

The service is organized into four layers:

- **HTTP layer**: Handles requests, validation, response formatting
- **Application layer**: Defines merge jobs and business logic
- **FFmpeg layer**: Builds and executes merge commands
- **Storage layer**: Writes uploads and outputs to disk

## Project Structure

```
audio-merge-api/
├─ cmd/
│  └─ api/
│     └─ main.go
├─ internal/
│  ├─ http/
│  │  ├─ merge_handler.go
│  │  └─ router.go
│  ├─ service/
│  │  └─ merge_service.go
│  ├─ ffmpeg/
│  │  ├─ command.go
│  │  └─ runner.go
│  └─ storage/
│     └─ local.go
├─ Dockerfile
├─ docker-compose.yml
├─ go.mod
└─ README.md
```

## Prerequisites

- Docker
- Docker Compose (optional, for easier deployment)

## Quick Start

### Using Docker Compose (Recommended)

1. Clone the repository and navigate to the project directory:
```bash
cd FreestyleDocker
```

2. Build and start the service:
```bash
docker compose up --build
```

3. The API will be available at `http://localhost:8080`

**Note:** If you're using an older version of Docker, use `docker-compose up --build` instead.

### Using Docker

1. Build the Docker image:
```bash
docker build -t audio-merge-api .
```

2. Run the container:
```bash
docker run -p 8080:8080 -v audio-storage:/tmp/audio-merge audio-merge-api
```

## API Usage

### POST /merge

Merge two audio files into one output.

**Request:**

```bash
curl -X POST http://localhost:8080/merge \
  -F "file1=@/path/to/audio1.mp3" \
  -F "file2=@/path/to/audio2.mp3" \
  -F "format=mp3" \
  -F "mode=mix" \
  -F "duration=longest"
```

**Parameters:**

- `file1` (required): First audio file
- `file2` (required): Second audio file
- `format` (optional): Output format (mp3, wav, aac, m4a, flac). Default: mp3
- `mode` (optional): Merge mode (mix). Default: mix
- `duration` (optional): Duration handling (shortest, longest). Default: longest

**Success Response:**

```json
{
  "job_id": "merge_abc123",
  "status": "completed",
  "output_url": "/downloads/merge_abc123.mp3"
}
```

**Error Response:**

```json
{
  "error": "invalid input: file2 missing"
}
```

### GET /downloads/{job_id}

Download the merged audio file.

**Request:**

```bash
curl -O http://localhost:8080/downloads/merge_abc123.mp3
```

## Configuration

Environment variables:

- `PORT`: Server port (default: 8080)
- `STORAGE_DIR`: Directory for storing files (default: /tmp/audio-merge)
- `FFMPEG_TIMEOUT`: Maximum time for FFmpeg execution (default: 5m)

## Development

### Local Development (Linux/WSL2)

If you're on Windows, the recommended approach is to use:

1. **WSL2 with Docker**: Best for local hybrid development
2. **Linux VM with Docker + VS Code Remote SSH**: Best control
3. **GitHub Codespaces**: Fastest onboarding

### Building Locally

1. Install Go 1.21 or later
2. Install FFmpeg
3. Install dependencies:
```bash
go mod download
```

4. Run the server:
```bash
go run cmd/api/main.go
```

## Testing

Test the API with sample audio files:

```bash
# Test merge endpoint
curl -X POST http://localhost:8080/merge \
  -F "file1=@testdata/sample1.mp3" \
  -F "file2=@testdata/sample2.mp3" \
  -F "format=mp3"

# Download the result
curl -O http://localhost:8080/downloads/merge_{job_id}.mp3
```

## Security Notes

- Upload size is limited to 100MB by default (configurable)
- Files are written only to job-specific temporary directories
- FFmpeg commands are built from fixed arguments and validated values
- Container runs as non-root user
- For public deployment, add authentication and rate limiting

## Troubleshooting

### FFmpeg not found

Ensure FFmpeg is installed in the container. The Dockerfile includes FFmpeg installation via Alpine package manager.

### Permission errors

The container runs as a non-root user (appuser:appuser). Ensure the storage directory has proper permissions.

### Timeout errors

Increase the `FFMPEG_TIMEOUT` environment variable if processing large files.

## License

This project is provided as-is for educational and development purposes.
