package ffmpeg

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"time"
)

type FFmpegRunner struct {
	timeout time.Duration
}

func NewFFmpegRunner(timeout time.Duration) *FFmpegRunner {
	return &FFmpegRunner{
		timeout: timeout,
	}
}

func (r *FFmpegRunner) Run(cmd *MergeCommand) error {
	log.Printf("FFmpegRunner: Executing command: %s", cmd.String())

	ffmpegCmd := exec.Command("ffmpeg", cmd.Build()...)

	var stderr bytes.Buffer
	ffmpegCmd.Stderr = &stderr

	if err := ffmpegCmd.Start(); err != nil {
		log.Printf("FFmpegRunner: Failed to start command: %v", err)
		return fmt.Errorf("failed to start ffmpeg: %w", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- ffmpegCmd.Wait()
	}()

	select {
	case err := <-done:
		if err != nil {
			log.Printf("FFmpegRunner: Command failed: %v", err)
			log.Printf("FFmpegRunner: stderr: %s", stderr.String())
			return fmt.Errorf("ffmpeg execution failed: %w, stderr: %s", err, stderr.String())
		}
		log.Printf("FFmpegRunner: Command completed successfully")
		return nil
	case <-time.After(r.timeout):
		log.Printf("FFmpegRunner: Command timed out after %v", r.timeout)
		ffmpegCmd.Process.Kill()
		return fmt.Errorf("ffmpeg execution timed out after %v", r.timeout)
	}
}
