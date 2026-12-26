package stream

import (
	"log/slog"
	neturl "net/url"
	"os"
	"strings"

	"mfg-dl/internal/ffmpeg"

	"github.com/Eyevinn/hls-m3u8/m3u8"
)

func DownloadMaster(url, uri, output string) {
	base, err := neturl.Parse(url)
	if err != nil {
		slog.Error("invalid playlist url", "url", url, "err", err)
		return
	}
	ref, err := neturl.Parse(uri)
	if err != nil {
		slog.Error("invalid uri", "uri", uri, "err", err)
		return
	}

	full := base.ResolveReference(ref).String()

	body, err := Client.Get(full)
	if err != nil {
	}

	pl, kind, err := m3u8.DecodeFrom(body.Body, false)
	if kind != m3u8.MASTER || err != nil {
		slog.Error("invalid masterplaylist or wrong kind", "kind", kind, "err", err)
	}

	master := pl.(*m3u8.MasterPlaylist)

	// for now i just return the first element but it should probbably
	// have a like picker or select the best quality stream

	var best *m3u8.Variant
	for _, alta := range master.Variants {
		if strings.Contains(alta.Codecs, "mp4a") {
			best = alta
			continue
		}
	}

	var audio *m3u8.Alternative
	for _, alt := range best.Alternatives {
		if alt.Type == "AUDIO" && alt.GroupId == best.Audio && alt.URI != "" {
			if audio == nil || alt.Default {
				audio = alt
			}
		}
	}

	if audio == nil {
		DownloadPlaylist(url, best.URI, output)
		return
	}

	videoFile := output + ".video.mp4"
	audioFile := output + ".audio.mp4"
	defer os.Remove(videoFile)
	defer os.Remove(audioFile)

	DownloadPlaylist(url, best.URI, videoFile)
	DownloadPlaylist(url, audio.URI, audioFile)

	err = ffmpeg.Mux(videoFile, audioFile, output)
	if err != nil {
		slog.Error("could not mux video and audio", "output", output, "err", err)
	}
}

func DownloadPlaylist(url, uri, output string) {
	playlistUrl := url + uri

	slog.Debug("requesting url", "url", playlistUrl)
	body, err := Client.Get(playlistUrl)
	if err != nil {
	}

	pl, kind, err := m3u8.DecodeFrom(body.Body, false)
	if kind != m3u8.MEDIA || err != nil {
		slog.Error("invalid playlist or wrong kind", "kind", kind, "err", err)
	}

	media := pl.(*m3u8.MediaPlaylist)

	downloadSegments(url, output, media.Map, media.GetAllSegments())
}
