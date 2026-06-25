package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"path/filepath"

	"audio-merge-api/internal/ffmpeg"
	"audio-merge-api/internal/storage"
)

type MergeRequest struct {
	JobID     string
	File1     []byte
	File1Name string
	File2     []byte
	File2Name string
	Format    string
	Mode      string
	Duration  string
}

type MergeResult struct {
	JobID   string
	Format  string
	Path    string
}

type MergeService struct {
	storage *storage.LocalStorage
	ffmpeg  *ffmpeg.FFmpegRunner
}

func NewMergeService(storage *storage.LocalStorage, ffmpeg *ffmpeg.FFmpegRunner) *MergeService {
	return &MergeService{
		storage: storage,
		ffmpeg:  ffmpeg,
	}
}

func GenerateJobID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return "merge_" + hex.EncodeToString(b)
}

func (s *MergeService) Merge(req *MergeRequest) (*MergeResult, error) {
	log.Printf("MergeService: Starting merge for job %s", req.JobID)

	jobDir, err := s.storage.CreateJobDirectory(req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to create job directory: %w", err)
	}

	file1Path := filepath.Join(jobDir, "input1"+filepath.Ext(req.File1Name))
	file2Path := filepath.Join(jobDir, "input2"+filepath.Ext(req.File2Name))

	if err := s.storage.SaveFile(file1Path, req.File1); err != nil {
		return nil, fmt.Errorf("failed to save file1: %w", err)
	}

	if err := s.storage.SaveFile(file2Path, req.File2); err != nil {
		return nil, fmt.Errorf("failed to save file2: %w", err)
	}

	outputPath := filepath.Join(jobDir, "output."+req.Format)

	cmd := ffmpeg.NewMergeCommand(file1Path, file2Path, outputPath, req.Duration)

	log.Printf("MergeService: Executing FFmpeg command for job %s", req.JobID)
	if err := s.ffmpeg.Run(cmd); err != nil {
		return nil, fmt.Errorf("ffmpeg execution failed: %w", err)
	}

	if !s.storage.FileExists(outputPath) {
		return nil, fmt.Errorf("output file was not created")
	}

	log.Printf("MergeService: Merge completed for job %s", req.JobID)

	return &MergeResult{
		JobID:  req.JobID,
		Format: req.Format,
		Path:   outputPath,
	}, nil
}

func (s *MergeService) GetOutputPath(jobID string) (string, error) {
	outputDir := s.storage.GetJobDirectory(jobID)
	if outputDir == "" {
		return "", fmt.Errorf("job not found")
	}

	matches, err := filepath.Glob(filepath.Join(outputDir, "output.*"))
	if err != nil {
		return "", fmt.Errorf("failed to find output file: %w", err)
	}

	if len(matches) == 0 {
		return "", fmt.Errorf("output file not found")
	}

	return matches[0], nil
}
