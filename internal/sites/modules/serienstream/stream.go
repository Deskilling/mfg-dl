package serienstream

import (
	"log/slog"
	"strings"

	"mfg-dl/internal/sites/model"

	"github.com/gocolly/colly/v2"
)

func (service *Serienstream) Streams(episode model.Episode) (streams []model.Stream, err error) {
	slog.Debug("gettings streams", "episode", episode)
	return service.streamsFromUrl(episode.Url, episode)
}

func (service *Serienstream) streamsFromUrl(url string, episode model.Episode) (streams []model.Stream, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`button.link-box.btn.btn-dark[data-provider-name][data-language-label]`, func(e *colly.HTMLElement) {
		language := strings.TrimSpace(e.Attr("data-language-label"))
		hoster := strings.TrimSpace(e.Attr("data-provider-name"))

		dataPlayUrl := strings.TrimSpace(e.Attr("data-play-url"))
		if dataPlayUrl != "" {
			dataPlayUrl = e.Request.AbsoluteURL(dataPlayUrl)
		}

		streams = append(streams, model.Stream{
			Service: service.Name(),
			Name:    episode.Name,

			SeasonNum:               episode.SeasonNum,
			EpisodeTitle:            episode.EpisodeTitle,
			EpisodeAlternativeTitle: episode.EpisodeAlternativeTitle,
			EpisodeNum:              episode.EpisodeNum,

			Language: language,
			Hoster:   hoster,
			Url:      dataPlayUrl,
		})
	})

	err = c.Visit(url)
	if err != nil {
		slog.Error("failed visiting url", "err", err)
	}
	c.Wait()

	return streams, nil
}
