package stream

import (
	"io"
	"log/slog"
	"os"

	"mfg-dl/internal/ffmpeg"
)

func convertTS(dir, output string) {
	args := []string{"-f", "concat", "-safe", "0", "-nostats", "-loglevel", "error", "-y", "input", "-c", "copy", "output"}
	err := ffmpeg.ConvertTSFilesToVideo(dir, output, args)
	if err != nil {
		slog.Error("failed putting segments together with ffmpeg", "dir", dir, "output", output, "err", err)
	}
}

func joinFMP4(tempPath, output string, count int) {
	out, err := os.Create(output)
	if err != nil {
		slog.Error("failed creating output file", "output", output, "err", err)
		return
	}
	defer out.Close()

	initFile, err := os.Open(initPath(tempPath))
	if err != nil {
		slog.Error("failed opening init segment", "path", initPath(tempPath), "err", err)
		return
	}
	_, err = io.Copy(out, initFile)
	initFile.Close()
	if err != nil {
		slog.Error("failed writing init file", "output", output, "err", err)
		return
	}

	for i := range count {
		path := segmentPath(tempPath, i)

		seg, err := os.Open(path)
		if err != nil {
			slog.Error("failed opening segment", "path", path, "err", err)
			return
		}

		_, err = io.Copy(out, seg)
		seg.Close()
		if err != nil {
			slog.Error("failed wrinting segment", "path", path, "output", output, "err", err)
			return
		}

		os.Remove(path)
	}
}
