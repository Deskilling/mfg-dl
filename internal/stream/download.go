package stream

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"mfg-dl/internal/core"

	"github.com/Eyevinn/hls-m3u8/m3u8"
)

func segmentPath(tempPath string, i int) string {
	return filepath.Join(tempPath, fmt.Sprintf("%d.ts", i))
}

func initPath(tempPath string) string {
	return filepath.Join(tempPath, "init.mp4")
}

func downloadSegments(url, output string, initMap *m3u8.Map, segments []*m3u8.MediaSegment) {
	workers := core.GetConfig().Downloads.MaxSegmentConcurrency
	tempPath := filepath.Join(core.GetConfig().Location.Temp, "segments")

	err := os.MkdirAll(tempPath, 0o755)
	if err != nil {
		slog.Error("could not create temp dir", "path", tempPath, "err", err)
		return
	}

	dir, err := os.MkdirTemp(tempPath, "*")
	if err != nil {
		slog.Error("could not create temp dir", "path", tempPath, "err", err)
		return
	}

	isFMP4 := initMap != nil
	if isFMP4 {
		downloadSegment(url+initMap.URI, initPath(dir))
	}

	jobs := make(chan int)
	var wg sync.WaitGroup

	var downloaded, finished atomic.Int64
	core.Progress(0, 0)

	for range workers {
		wg.Go(func() {
			for i := range jobs {
				written := downloadSegment(url+segments[i].URI, segmentPath(dir, i))

				done := downloaded.Add(written)
				count := finished.Add(1)
				core.Progress(done, done/count*int64(len(segments)))
			}
		})
	}

	for i := range segments {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	if isFMP4 {
		joinFMP4(dir, output, len(segments))
	} else {
		convertTS(dir, output)
	}
}

func downloadSegment(url, path string) int64 {
	resp, err := Client.Get(url)
	if err != nil {
		slog.Error("failed requiest segment", "url", url, "err", err)
		return 0
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("bad segment response", "url", url, "status", resp.StatusCode)
		return 0
	}

	out, err := os.Create(path)
	if err != nil {
		slog.Error("failed creating segment file", "path", path, "err", err)
		return 0
	}
	defer out.Close()

	written, err := io.Copy(out, resp.Body)
	if err != nil {
		slog.Error("faield writing segment", "url", url, "path", path, "err", err)
	}
	return written
}
