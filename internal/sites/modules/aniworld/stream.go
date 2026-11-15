package aniworld

import (
	"log/slog"
	"strings"

	"mfg-dl/internal/sites/model"

	"github.com/gocolly/colly/v2"
)

func (service *Aniworld) Streams(episode model.Episode) (streams []model.Stream, err error) {
	slog.Debug("extracting streams for", "episode", episode)
	return service.streamsFromUrl(episode.Url, episode)
}

func (service *Aniworld) streamsFromUrl(url string, episode model.Episode) (streams []model.Stream, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`ul.row li[data-link-id]`, func(e *colly.HTMLElement) {
		language := strings.TrimSpace(e.Attr("data-lang-key"))
		dataLinkTarget := strings.TrimSpace(e.Attr("data-link-target"))

		hoster := strings.TrimSpace(e.ChildAttr(`a.watchEpisode i.icon`, "title"))
		if hoster != "" {
			hoster = strings.TrimPrefix(hoster, "Hoster ")
		}

		streams = append(streams, model.Stream{
			Service:                 service.Name(),
			Name:                    episode.Name,
			SeasonNum:               episode.SeasonNum,
			EpisodeTitle:            episode.EpisodeTitle,
			EpisodeAlternativeTitle: episode.EpisodeAlternativeTitle,
			EpisodeNum:              episode.EpisodeNum,

			Language: AniLanguages[language],
			Url:      BaseURL + dataLinkTarget,
			Hoster:   hoster,
		})
	})

	err = c.Visit(url)
	if err != nil {
		slog.Error("failed visiting site", "url", url, "err", err)
	}
	c.Wait()

	return streams, nil
}
