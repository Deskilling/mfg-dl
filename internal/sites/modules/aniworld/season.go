package aniworld

import (
	"fmt"
	"log/slog"
	"mfg-dl/internal/sites/model"
	"strings"

	"github.com/gocolly/colly/v2"
)

func (service *Aniworld) Seasons(result model.SearchResult) ([]model.Season, error) {
	slog.Debug("extracting seasons for", "searchResult", result)

	return service.seasonsFromUrl(result.Url, result)
}

func (service *Aniworld) seasonsFromUrl(url string, result model.SearchResult) (seasons []model.Season, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`div.hosterSiteDirectNav a[href#=/filme|/staffel-\d$]`, func(e *colly.HTMLElement) {
		href := strings.TrimSpace(e.Attr("href"))
		if href != "" {
			href = e.Request.AbsoluteURL(href)
		}

		seasonLabel := strings.TrimSpace(e.Attr("title"))

		seasonNum := strings.Join(strings.Fields(e.Text), " ")
		var seasonNumDigits strings.Builder
		for _, r := range seasonNum {
			if r >= '0' && r <= '9' {
				seasonNumDigits.WriteRune(r)
			}
		}

		seasons = append(seasons, model.Season{
			Service: service.Name(),
			Name:    result.Name,

			Url:         href,
			SeasonLabel: seasonLabel,
			SeasonNum:   fmt.Sprintf("%02s", seasonNumDigits.String()),
		})
	})

	err = c.Visit(url)
	if err != nil {
		slog.Error("failed visiting", "err", err)
		return nil, err
	}
	c.Wait()

	return seasons, nil
}
