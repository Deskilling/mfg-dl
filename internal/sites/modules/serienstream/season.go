package serienstream

import (
	"fmt"
	"strings"

	"mfg-dl/internal/sites/model"

	"github.com/gocolly/colly/v2"
)

func (service *Serienstream) Seasons(result model.SearchResult) (seasons []model.Season, err error) {
	return service.seasonsFromUrl(result.Url, result)
}

func (service *Serienstream) seasonsFromUrl(url string, result model.SearchResult) (seasons []model.Season, err error) {
	c := colly.NewCollector(
		colly.MaxDepth(1),
	)

	c.OnHTML(`a.alphabet-link.nav-link[href#=/staffel-\d+/?$]`, func(e *colly.HTMLElement) {
		href := strings.TrimSpace(e.Attr("href"))
		if href != "" {
			href = e.Request.AbsoluteURL(href)
		}

		seasonNum := strings.TrimSpace(e.Attr("data-season-pill"))
		var seasonNumDigits strings.Builder
		for _, r := range seasonNum {
			if r >= '0' && r <= '9' {
				seasonNumDigits.WriteRune(r)
			}
		}

		seasonLabel := strings.Join(strings.Fields(e.Text), " ")
		if strings.Contains(seasonLabel, "Filme") {
			seasonLabel = "Alle " + seasonLabel
		} else {
			seasonLabel = "Staffel " + seasonLabel
		}

		seasons = append(seasons, model.Season{
			Service: service.Name(),
			Name:    result.Name,

			Url:         href,
			SeasonNum:   fmt.Sprintf("%02s", seasonNumDigits.String()),
			SeasonLabel: fmt.Sprintf("%02s", seasonLabel),
		})
	})

	err = c.Visit(url)
	if err != nil {
		return nil, err
	}
	c.Wait()
	return seasons, nil
}
