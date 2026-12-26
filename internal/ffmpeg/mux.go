package ffmpeg

import (
	"os"
	"os/exec"
)

func Mux(video, audio, output string) error {
	cmd := exec.Command("ffmpeg", "-y", "-v", "error",
		"-i", video,
		"-i", audio,
		"-map", "0:v", "-map", "1:a",
		"-c", "copy",
		output,
	) // #nosec G204 -- paths should be legit

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
