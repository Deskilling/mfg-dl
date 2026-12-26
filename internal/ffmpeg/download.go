package ffmpeg

import (
	"bufio"
	"fmt"
	"log/slog"
	"os/exec"
	"strconv"
	"strings"

	"mfg-dl/internal/core"

	"github.com/Deskilling/gopkg/pkg/filesystem"
)

func GetTotalMicro(url string) (totalMicro int, err error) {
	args := []string{
		"-v", "error",
		"-i", url,
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
	}

	out, err := exec.Command("ffprobe", args...).Output() // #nosec G204 -- fixed binary, url is passed as a single arg
	if err != nil {
		return 0, err
	}

	durStr := strings.TrimSpace(string(out))
	if durStr == "" {
		return 0, nil
	}

	durSec, err := strconv.ParseFloat(durStr, 64)
	if err != nil {
		return 0, err
	}

	return int(durSec * 1000 * 1000), nil
}

func DownloadHLS(url, output string) (err error) {
	err = filesystem.CreatePath(output)
	if err != nil {
		return fmt.Errorf("failed creating video file: %w", err)
	}

	totalMicro, _ := GetTotalMicro(url)

	args := []string{
		"-y",
		"-user_agent", "Mozilla/5.0",
		"-reconnect", "1",
		"-reconnect_streamed", "1",
		"-reconnect_delay_max", "5",
		"-progress", "pipe:1",
		"-i", url,
		"-c", "copy",
		output,
	}

	cmd := exec.Command("ffmpeg", args...) // #nosec G204 -- fixed binary, url is passed as a single arg

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	cmd.Stderr = nil

	err = cmd.Start()
	if err != nil {
		return err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		var size, outMicro int64
		scanner := bufio.NewScanner(stdoutPipe)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			key, value, _ := strings.Cut(line, "=")

			switch key {
			case "total_size":
				n, err := strconv.ParseInt(value, 10, 64)
				if err == nil {
					size = n
				}
			case "out_time_us":
				n, err := strconv.ParseInt(value, 10, 64)
				if err == nil {
					outMicro = n
				}
			case "progress":
				var total int64
				if totalMicro > 0 && outMicro > 0 {
					total = size * int64(totalMicro) / outMicro
				}
				core.Progress(size, total)
			}
		}
		err := scanner.Err()
		if err != nil {
			slog.Error("Failed reading from stdout", "err", err)
		}
	}()

	<-done
	err = cmd.Wait()
	if err != nil {
		return err
	}

	fmt.Println("Download complete.")
	return nil
}
