package exec

import (
	"fmt"
	"ofam.dev/ochazuke/tutorial"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (c *captured) Video(baseDir string) error {
	binary, err := exec.LookPath("vhs")
	if err != nil {
		return fmt.Errorf("find vhs: %w", err)
	}
	tape, err := filepath.Abs(c.paths.Tape)
	if err != nil {
		return err
	}
	path := filepath.Join(c.paths.Dir, c.options.Tape.OutputMP4)
	video, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	command := exec.Command(binary, tape, "-o", video)
	command.Dir = workingDirectory(baseDir, c.result.Spec.WorkDir)
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("run vhs: %w\n%s", err, strings.TrimSpace(string(output)))
	}
	info, err := os.Stat(video)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		return fmt.Errorf("generated video is empty: %s", video)
	}
	c.video = path
	c.options.HTML.VideoPath = c.options.Tape.OutputMP4
	return os.WriteFile(c.paths.HTML, []byte(tutorial.RenderHTML(c.result, c.options.HTML)), 0644)
}
