package aniworld

import (
	"fmt"
	"mfg-dl/internal/sites/model"
	"strings"

	"github.com/gocolly/colly/v2"
)

func (service *Aniworld) Episodes(season model.Season) ([]model.Episode, error) {
	return service.episodesFromURL(season.Url, season)
}

func (service *Aniworld) episodesFromURL(url string, season model.Season) (episodes []model.Episode, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`tr[itemprop="episode"]`, func(e *colly.HTMLElement) {
		episodeTitle := strings.Join(strings.Fields(e.DOM.Find(`td.seasonEpisodeTitle strong`).First().Text()), " ")
		episodeAlternativeTitle := strings.Join(strings.Fields(e.DOM.Find(`td.seasonEpisodeTitle span`).First().Text()), " ")

		if episodeTitle == "" {
			episodeTitle = episodeAlternativeTitle
		}

		episodeNum := strings.Join(strings.Fields(e.DOM.Find(`td[class*="season"][class*="EpisodeID"] a`).First().Text()), " ")
		var episodeNumDigits strings.Builder
		for _, r := range episodeNum {
			if r >= '0' && r <= '9' {
				episodeNumDigits.WriteRune(r)
			}
		}

		href := strings.TrimSpace(e.ChildAttr(`td[class*="season"][class*="EpisodeID"] a`, "href"))
		if href != "" {
			href = e.Request.AbsoluteURL(href)
		}

		episodes = append(episodes, model.Episode{
			Service:   service.Name(),
			Name:      season.Name,
			SeasonNum: season.SeasonNum,

			EpisodeTitle:            episodeTitle,
			EpisodeAlternativeTitle: episodeAlternativeTitle,
			EpisodeNum:              fmt.Sprintf("%02s", episodeNumDigits.String()),
			Url:                     href,
		})
	})

	err = c.Visit(url)
	if err != nil {
		return nil, err
	}
	c.Wait()
	return episodes, nil
}
