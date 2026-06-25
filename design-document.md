# Audio Merge API Design Document

## 1. Overview

This project is a Go-based HTTP API that receives audio files, merges two tracks into one output, and returns a downloadable result. The first public feature is `POST /merge`, implemented with FFmpeg running inside Docker. The design assumes development from a Windows computer, with the actual build and runtime environment on Linux via VM, cloud server, or remote Docker host. [code.visualstudio](https://code.visualstudio.com/docs/remote/remote-overview)

## 2. Goals

- Provide a simple API for uploading audio files and requesting a merge operation.
- Use Go for the web service layer.
- Use FFmpeg for audio processing.
- Run the service in Docker for reproducibility.
- Support remote Linux development from a Windows machine with a lightweight local setup. [code.visualstudio](https://code.visualstudio.com/docs/containers/ssh)

## 3. Non-Goals

- No media transcoding pipeline beyond the first merge feature.
- No authentication system in the first version.
- No distributed queue or worker farm in the first version.
- No browser UI in the first version.
- No long-term storage strategy beyond local disk or mounted volume.

## 4. Target Use Case

The initial use case is merging two audio tracks into one output file. A client uploads two audio files and optionally provides merge options such as output format or mix behavior. The server invokes FFmpeg, stores the result, and returns the merged file or a job reference for later download. FFmpeg’s `amix` filter is the standard fit for combining two audio streams into one mixed output. [gist.github](https://gist.github.com/LukasKnuth/4d7ee6812ccb221b2775e984516b56d4)

## 5. High-Level Architecture

The service is organized into four layers:

- HTTP layer: handles requests, validation, response formatting.
- Application layer: defines merge jobs and business logic.
- FFmpeg layer: builds and executes merge commands.
- Storage layer: writes uploads and outputs to disk or object storage.

The simplest first implementation is synchronous: the request blocks until FFmpeg finishes. A later version can move to async jobs if processing becomes slow or files become large.

## 6. Endpoint Specification

### `POST /merge`

Purpose: merge two audio files into one output.

#### Request format

Use `multipart/form-data` with:

- `file1`: first audio file.
- `file2`: second audio file.
- `format` optional: output format such as `wav`, `mp3`, or `aac`.
- `mode` optional: `mix` for audio mixing.
- `duration` optional: `shortest` or `longest`.

#### Response format

Success:

```json
{
  "job_id": "merge_123",
  "status": "completed",
  "output_url": "/downloads/merge_123.mp3"
}
```

Error:

```json
{
  "error": "invalid input: file2 missing"
}
```

## 7. Merge Behavior

For a basic audio merge, the server should run FFmpeg with a filter graph. If the desired behavior is to combine both tracks into one mixed track, `amix` is the right default. If you need sequential joining instead of mixing, that is a separate mode and should not be confused with mixing. [eriosoftware](https://eriosoftware.com/blog/merge-audio-video-ffmpeg)

Recommended defaults:

- Mix both inputs into one track.
- Preserve the longest duration by default.
- Output as AAC or MP3 unless another format is requested.
- Normalize or volume-balance only if explicitly enabled.

## 8. Request Flow

1. Client sends `POST /merge` with two uploaded audio files.
2. Server validates content type, file count, and size limits.
3. Server saves inputs into a temporary job directory.
4. Server assembles an FFmpeg command.
5. Server runs FFmpeg and captures stderr/stdout.
6. Server checks exit status and output file creation.
7. Server returns the result file or a job response.

This flow is intentionally simple so you can debug the end-to-end pipeline before introducing queues, workers, or cloud storage.

## 9. FFmpeg Execution Model

The recommended implementation is to call the FFmpeg binary from Go using `os/exec`. This is usually easier to maintain than binding directly to a multimedia library, because FFmpeg’s command-line options are the canonical interface for audio workflows. The command should be built from safe, validated inputs and executed with a timeout. [php](https://www.php.cn/ja/faq/614917.html)

Example conceptual command:

```bash
ffmpeg -i file1 -i file2 -filter_complex "amix=inputs=2:duration=longest" output.mp3
```

For more control, the implementation can map explicit streams and set codec options depending on the output format. [gist.github](https://gist.github.com/LukasKnuth/4d7ee6812ccb221b2775e984516b56d4)

## 10. API Validation Rules

The endpoint should reject:

- Requests without exactly two input files.
- Files larger than the configured maximum size.
- Unsupported output formats.
- Unsupported MIME types if strict validation is enabled.
- Requests with missing or empty file fields.

The service should also validate that uploaded files are actually readable audio and not corrupted data.

## 11. Storage Strategy

For version 1, use local filesystem storage inside the container or a mounted Docker volume. Each job gets a unique working directory containing:

- Input files.
- Temporary working files.
- Output file.
- Log file if needed.

This is sufficient for development and a first production prototype. Later, the same interface can be adapted to S3-compatible storage or shared network storage.

## 12. Error Handling

The API should distinguish:

- Client errors: invalid request, missing file, unsupported format.
- Processing errors: FFmpeg failure, codec problem, corrupted audio.
- System errors: disk full, permissions, timeout, internal exception.

Return structured JSON errors with HTTP status codes such as `400`, `415`, `422`, and `500`.

## 13. Observability

Minimum observability should include:

- Structured logs for request start and end.
- Job ID in every log line.
- FFmpeg stderr capture for debugging.
- Basic metrics later, such as request count, processing duration, and failure count.

For a media API, FFmpeg stderr is especially valuable because it contains codec details and filter errors.

## 14. Security Notes

The endpoint must limit upload size to avoid abuse. It should write files only into job-specific temporary directories and should not trust client-provided filenames. FFmpeg commands should be built from fixed arguments and validated values, not from raw shell strings. If the API is exposed publicly later, add authentication and rate limiting.

## 15. Docker Design

The runtime container should include:

- The Go server binary.
- FFmpeg.
- A non-root user if possible.
- A writable temp path.
- Port exposure for the API.

A multi-stage Docker build is recommended: build the Go binary in one stage, then copy it into a smaller runtime stage that includes FFmpeg. Containerized FFmpeg APIs are a common pattern and well suited to repeatable builds. [portalzine](https://portalzine.de/de/day-47-ffmpeg-api-http-driven-media-processing-in-a-single-container-7-days-of-docker/)

## 16. Remote Development Setup

Because the local Windows machine is limited, the best workflow is to develop against a remote Linux environment. VS Code supports remote development over SSH to a VM or remote machine, and it can also connect to a remote Docker host over SSH. If you prefer a managed environment, GitHub Codespaces is also designed for container-based development workflows. [code.visualstudio](https://code.visualstudio.com/remote/advancedcontainers/develop-remote-host)

Recommended choices:

- **Best control:** Linux VM with Docker + VS Code Remote SSH.
- **Fastest onboarding:** GitHub Codespaces.
- **Best local hybrid:** WSL2 plus Docker, if your Windows laptop can handle it.

## 17. Suggested Repository Layout

```text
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
├─ migrations/        # optional later
├─ testdata/
├─ Dockerfile
├─ docker-compose.yml
└─ README.md
```

This structure separates transport concerns from media-processing logic and keeps the FFmpeg execution isolated.

## 18. Implementation Steps

1. Create the Go module.
2. Build a minimal HTTP server with `net/http`.
3. Add `POST /merge` with multipart file upload support.
4. Save uploads to temp files.
5. Add FFmpeg command execution with `os/exec`.
6. Return merged output as a file download.
7. Add validation and size limits.
8. Containerize the app with Docker.
9. Test locally inside Linux or a Linux container.
10. Move development to a remote Linux VM or Codespaces if local resources are insufficient.

Handling uploads with `multipart/form-data` is the standard Go pattern for file-based endpoints. Once uploads work, the FFmpeg layer can be tested independently by feeding it known sample files. [youtube](https://www.youtube.com/watch?v=DvJJc8Rc43M)

## 19. Initial Acceptance Criteria

The first version is complete when:

- `POST /merge` accepts two valid audio files.
- The server merges them successfully with FFmpeg.
- The API returns a downloadable output.
- Invalid requests return clear JSON errors.
- The service runs inside Docker.
- The project can be developed remotely from Windows.

## 20. Recommended First Version

For a first working release, I recommend:

- Synchronous `POST /merge`.
- Two uploaded files only.
- `amix`-based mixing.
- MP3 or WAV output.
- Local disk storage.
- Docker-based runtime.