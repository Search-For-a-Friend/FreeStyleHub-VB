package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"

	"audio-merge-api/internal/service"
	"github.com/gorilla/mux"
)

type MergeHandler struct {
	mergeService *service.MergeService
	maxUploadSize int64
}

func NewMergeHandler(mergeService *service.MergeService, maxUploadSize int64) *MergeHandler {
	return &MergeHandler{
		mergeService:  mergeService,
		maxUploadSize: maxUploadSize,
	}
}

func (h *MergeHandler) HandleMerge(w http.ResponseWriter, r *http.Request) {
	log.Printf("POST /merge - starting request")

	if err := r.ParseMultipartForm(h.maxUploadSize); err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, `{"error": "request too large"}`, http.StatusRequestEntityTooLarge)
		return
	}

	file1, file1Header, err := r.FormFile("file1")
	if err != nil {
		log.Printf("Error getting file1: %v", err)
		http.Error(w, `{"error": "invalid input: file1 missing"}`, http.StatusBadRequest)
		return
	}
	defer file1.Close()

	file2, file2Header, err := r.FormFile("file2")
	if err != nil {
		log.Printf("Error getting file2: %v", err)
		http.Error(w, `{"error": "invalid input: file2 missing"}`, http.StatusBadRequest)
		return
	}
	defer file2.Close()

	format := r.FormValue("format")
	if format == "" {
		format = "mp3"
	}

	mode := r.FormValue("mode")
	if mode == "" {
		mode = "mix"
	}

	duration := r.FormValue("duration")
	if duration == "" {
		duration = "longest"
	}

	if !h.isValidFormat(format) {
		log.Printf("Invalid format: %s", format)
		http.Error(w, `{"error": "invalid input: unsupported format"}`, http.StatusBadRequest)
		return
	}

	if mode != "mix" {
		log.Printf("Invalid mode: %s", mode)
		http.Error(w, `{"error": "invalid input: unsupported mode"}`, http.StatusBadRequest)
		return
	}

	if duration != "shortest" && duration != "longest" {
		log.Printf("Invalid duration: %s", duration)
		http.Error(w, `{"error": "invalid input: unsupported duration"}`, http.StatusBadRequest)
		return
	}

	jobID := service.GenerateJobID()

	file1Data, err := io.ReadAll(file1)
	if err != nil {
		log.Printf("Error reading file1: %v", err)
		http.Error(w, `{"error": "error reading file1"}`, http.StatusInternalServerError)
		return
	}

	file2Data, err := io.ReadAll(file2)
	if err != nil {
		log.Printf("Error reading file2: %v", err)
		http.Error(w, `{"error": "error reading file2"}`, http.StatusInternalServerError)
		return
	}

	req := &service.MergeRequest{
		JobID:     jobID,
		File1:     file1Data,
		File1Name: file1Header.Filename,
		File2:     file2Data,
		File2Name: file2Header.Filename,
		Format:    format,
		Mode:      mode,
		Duration:  duration,
	}

	result, err := h.mergeService.Merge(req)
	if err != nil {
		log.Printf("Error merging files: %v", err)
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"job_id":     result.JobID,
		"status":     "completed",
		"output_url": fmt.Sprintf("/downloads/%s.%s", result.JobID, result.Format),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	log.Printf("POST /merge - completed successfully, job_id: %s", jobID)
}

func (h *MergeHandler) HandleDownload(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobIDWithExt := vars["job_id"]
	
	// Strip file extension to get the actual job ID
	jobID := jobIDWithExt[:len(jobIDWithExt)-len(filepath.Ext(jobIDWithExt))]

	log.Printf("GET /downloads/%s - starting download", jobID)

	outputPath, err := h.mergeService.GetOutputPath(jobID)
	if err != nil {
		log.Printf("Error getting output path: %v", err)
		http.Error(w, `{"error": "file not found"}`, http.StatusNotFound)
		return
	}

	ext := filepath.Ext(outputPath)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filepath.Base(outputPath)))
	w.Header().Set("Content-Type", h.getContentType(ext))

	http.ServeFile(w, r, outputPath)
	log.Printf("GET /downloads/%s - download completed", jobID)
}

func (h *MergeHandler) isValidFormat(format string) bool {
	validFormats := map[string]bool{
		"mp3":  true,
		"wav":  true,
		"aac":  true,
		"m4a":  true,
		"flac": true,
	}
	return validFormats[strings.ToLower(format)]
}

func (h *MergeHandler) getContentType(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".aac":
		return "audio/aac"
	case ".m4a":
		return "audio/mp4"
	case ".flac":
		return "audio/flac"
	default:
		return "application/octet-stream"
	}
}
