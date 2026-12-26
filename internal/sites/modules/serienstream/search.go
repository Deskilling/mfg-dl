package serienstream

import (
	"encoding/json"
	"fmt"
	"net/url"

	"mfg-dl/internal/sites/model"

	"github.com/gocolly/colly/v2"
	"github.com/gocolly/colly/v2/debug"
)

type searchResult struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type searchResponse struct {
	Shows []searchResult `json:"shows"`
}

func (service *Serienstream) Search(term string) (pages []model.SearchResult, err error) {
	c := colly.NewCollector(colly.MaxDepth(1), colly.Debugger(&debug.LogDebugger{}))

	var scrapeErr error
	c.OnError(func(r *colly.Response, err error) {
		if scrapeErr == nil {
			scrapeErr = fmt.Errorf("%s: %w", r.Request.URL, err)
		}
	})

	c.OnResponse(func(r *colly.Response) {
		var response searchResponse
		err := json.Unmarshal(r.Body, &response)
		if err != nil {
			scrapeErr = fmt.Errorf("%s: %w", r.Request.URL, err)
			return
		}
		for _, item := range response.Shows {
			itemURL := item.URL
			if itemURL != "" {
				itemURL = r.Request.AbsoluteURL(itemURL)
			}
			if item.Name == "" || itemURL == "" {
				continue
			}
			pages = append(pages, model.SearchResult{
				Name: item.Name,
				Url:  itemURL,
			})
		}
	})

	err = c.Visit(SerienstreamEndpoints["search"] + url.QueryEscape(term))
	if err != nil {
		return nil, err
	}
	return pages, scrapeErr
}
