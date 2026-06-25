package storage

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		panic(fmt.Sprintf("failed to create base directory: %v", err))
	}
	return &LocalStorage{
		baseDir: baseDir,
	}
}

func (s *LocalStorage) CreateJobDirectory(jobID string) (string, error) {
	jobDir := filepath.Join(s.baseDir, jobID)
	if err := os.MkdirAll(jobDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create job directory: %w", err)
	}
	return jobDir, nil
}

func (s *LocalStorage) SaveFile(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	return nil
}

func (s *LocalStorage) FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func (s *LocalStorage) GetJobDirectory(jobID string) string {
	jobDir := filepath.Join(s.baseDir, jobID)
	info, err := os.Stat(jobDir)
	if err != nil || !info.IsDir() {
		return ""
	}
	return jobDir
}

func (s *LocalStorage) CleanupJob(jobID string) error {
	jobDir := s.GetJobDirectory(jobID)
	if jobDir == "" {
		return nil
	}
	return os.RemoveAll(jobDir)
}

func (s *LocalStorage) ListJobs() ([]string, error) {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read base directory: %w", err)
	}

	var jobs []string
	for _, entry := range entries {
		if entry.IsDir() {
			jobs = append(jobs, entry.Name())
		}
	}
	return jobs, nil
}

func (s *LocalStorage) GetDiskUsage() (int64, error) {
	var size int64
	err := filepath.WalkDir(s.baseDir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			size += info.Size()
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("failed to calculate disk usage: %w", err)
	}
	return size, nil
}
