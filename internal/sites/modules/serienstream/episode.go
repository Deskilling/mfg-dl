package serienstream

import (
	"fmt"
	"log/slog"
	"strings"

	"mfg-dl/internal/sites/model"

	"github.com/gocolly/colly/v2"
)

func (service *Serienstream) Episodes(season model.Season) (episodes []model.Episode, err error) {
	return service.episodesFromUrl(season.Url, season)
}

func (service *Serienstream) episodesFromUrl(url string, season model.Season) (episodes []model.Episode, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`tr.episode-row`, func(e *colly.HTMLElement) {
		episodeTitle := strings.Join(strings.Fields(e.DOM.Find(`strong.d-block.episode-title-ger`).First().Text()), " ")
		episodeAlternativeTitle := strings.Join(strings.Fields(e.DOM.Find(`span.episode-title-eng`).First().Text()), " ")
		episodeNum := strings.Join(strings.Fields(e.DOM.Find(`th.fw-semibold.episode-number-cell`).First().Text()), " ")

		onclick := strings.TrimSpace(e.Attr("onclick"))
		if onclick != "" {
			onclick = strings.TrimPrefix(onclick, "window.location='")
			onclick = strings.TrimSuffix(onclick, "'")
			onclick = e.Request.AbsoluteURL(onclick)
		}

		episodes = append(episodes, model.Episode{
			Service: service.Name(),
			Name:    season.Name,

			SeasonNum: season.SeasonNum,

			EpisodeTitle:            episodeTitle,
			EpisodeAlternativeTitle: episodeAlternativeTitle,
			EpisodeNum:              fmt.Sprintf("%02s", episodeNum),
			Url:                     onclick,
		})
	})

	err = c.Visit(url)
	if err != nil {
		slog.Error("failed visiting url", "err", err)
	}
	c.Wait()

	return episodes, err
}
