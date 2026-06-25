package ffmpeg

import (
	"fmt"
	"strings"
)

type MergeCommand struct {
	Input1   string
	Input2   string
	Output   string
	Duration string
}

func NewMergeCommand(input1, input2, output, duration string) *MergeCommand {
	return &MergeCommand{
		Input1:   input1,
		Input2:   input2,
		Output:   output,
		Duration: duration,
	}
}

func (c *MergeCommand) Build() []string {
	args := []string{
		"-i", c.Input1,
		"-i", c.Input2,
		"-filter_complex",
		fmt.Sprintf("amix=inputs=2:duration=%s", c.Duration),
		"-y",
		c.Output,
	}
	return args
}

func (c *MergeCommand) String() string {
	return "ffmpeg " + strings.Join(c.Build(), " ")
}
