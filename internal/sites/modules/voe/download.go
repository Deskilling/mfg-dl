package voe

import (
	"fmt"
	"regexp"
	"strings"

	"mfg-dl/internal/core"
	"mfg-dl/internal/ffmpeg"
	"mfg-dl/internal/request"
	"mfg-dl/internal/stream"

	"github.com/Deskilling/gopkg/pkg/filesystem"
)

func (service Voe) BaseDownload(voeUrl, output string) (err error) {
	if filesystem.ExistPath(output) {
		return nil
	}

	baseHtml, err := request.Get(service.client, voeUrl)
	if err != nil {
		return fmt.Errorf("failed to get voe: %w", err)
	}

	baseUrl, err := VoeRedirect(string(baseHtml))
	if err != nil {
		return fmt.Errorf("failed to extract voe url: %w", err)
	}

	err = service.PlayerDownload(baseUrl, output)
	if err != nil {
		return fmt.Errorf("failed player download: %w", err)
	}

	return nil
}

func (service Voe) PlayerDownload(voeUrl, output string) (err error) {
	if filesystem.ExistPath(output) {
		return nil
	}

	parsed, err := Parse(voeUrl)
	if err != nil {
		return fmt.Errorf("failed parsing voe streams: %w", err)
	}

	parsed.Directory, _, _ = strings.Cut(parsed.FileCode, "/")

	if core.GetConfig().Downloads.FfmpegDownload {
		err = ffmpeg.DownloadHLS(parsed.Source, output)
		if err != nil {
			return fmt.Errorf("failed downloading hls stream with ffmpeg: %w", err)
		}

		return nil
	}

	baseUrl, err := GetBaseUrl(parsed.Source)
	if err != nil {
		return fmt.Errorf("failed getting voe baseurl: %w", err)
	}

	stream.DownloadMaster(baseUrl, strings.TrimPrefix(parsed.Source, baseUrl), output)
	return nil

	// Im currently rewriting the m3u8 parser and segment downloader
	// a recent change on voe broke this implementation

	/*
			masterTxt, err := request.Get(service.client, parsed.Source)
			if err != nil {
				return fmt.Errorf("failed get master file: %w", err)
			}

			master, err := m3u8.Parse(io.NopCloser(strings.NewReader(string(masterTxt))))
			if err != nil {
				return fmt.Errorf("failed parsing master file: %w", err)
			}

			baseUrl, err := GetBaseUrl(parsed.Source)
			if err != nil {
				return fmt.Errorf("failed getting voe baseurl: %w", err)
			}

			indexTxt, err := request.Get(service.client, baseUrl+master[0].URI)
			if err != nil {
				return fmt.Errorf("failed get index file: %w", err)
			}

			index, err := m3u8.ParseIndex(io.NopCloser(strings.NewReader(string(indexTxt))))
			if err != nil {
				return fmt.Errorf("failed parsing index: %w", err)
			}

			dir := fmt.Sprintf("%s/segments/%s/", core.GetConfig().Location.Temp, parsed.Directory)
			err = stream.DownloadSegments(index, baseUrl, dir)
			if err != nil {
				return fmt.Errorf("failed to download all segments for %s: %w", dir, err)
			}

			args := []string{"-f", "concat", "-safe", "0", "-nostats", "-loglevel", "error", "-y", "input", "-c", "copy", "output"}
			err = ffmpeg.ConvertTSFilesToVideo(dir, output, args)
			if err != nil {
				// TODO THIS ALSO MEANS IT FAILED IMPLEMENTATION BEFORE WAS KINDA ASS
				return fmt.Errorf("failed creating video out of segments: %w", err)

			}
		return nil
	*/
}

// Uses best available quality
// TODO
func GetBaseUrl(input string) (url string, err error) {
	re := regexp.MustCompile(`(.*?)/[^/]*\.m3u8`)
	match := re.FindStringSubmatch(input)

	if len(match) == 0 {
		return "", fmt.Errorf("no base url found in: %s", input)
	}

	return match[1] + "/", nil
}
