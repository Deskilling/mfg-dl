package search

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"sort"

	"mfg-dl/internal/request"
	"mfg-dl/internal/sites/model"
	"mfg-dl/internal/util"
)

// var tmdbAPIKey = "TMDB_API_KEY"

type SearchResult struct {
	Title  string
	Title2 string
	Title3 string
	Type   string
	Id     int
	Year   string
}

type tmdbResult struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Name         string  `json:"name"`
	Overview     string  `json:"overview"`
	Popularity   float64 `json:"popularity"`
	ReleaseDate  string  `json:"release_date"`
	FirstAirDate string  `json:"first_air_date"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
	PosterPath   string  `json:"poster_path"`
	MediaType    string  `json:"media_type"`

	Adult            bool     `json:"adult"`
	BackdropPath     string   `json:"backdrop_path"`
	GenreIDs         []int    `json:"genre_ids"`
	OriginalLanguage string   `json:"original_language"`
	OriginalTitle    string   `json:"original_title"`
	OriginalName     string   `json:"original_name"`
	OriginCountry    []string `json:"origin_country"`
	Softcore         bool     `json:"softcore"`
	Video            bool     `json:"video"`
	BsonID           string   `json:"bson_id"`

	// only set for media_type person
	Gender             int    `json:"gender"`
	KnownForDepartment string `json:"known_for_department"`
	ProfilePath        string `json:"profile_path"`
}

type tmdbResponse struct {
	Results []tmdbResult `json:"results"`
}

func Search(query string) (results []model.SearchResult, err error) {
	endpoint := fmt.Sprintf("https://www.themoviedb.org/search/multi?language=en&query=%s", url.QueryEscape(query))

	// https://www.themoviedb.org/search/multi?query=
	// https://api.themoviedb.org/3/search/multi?query=
	/*
		body, err := request.Get(endpoint, map[string]string{
			"Authorization": "Bearer " + tmdbAPIKey,
			"Accept":        "application/json",
		})
	*/

	body, err := request.Get(request.Client, endpoint)
	if err != nil {
		return nil, err
	}

	var result tmdbResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, err
	}

	sort.Slice(result.Results, func(i, j int) bool {
		return result.Results[i].Popularity > result.Results[j].Popularity
	})

	for _, v := range result.Results {
		if v.MediaType == "person" {
			continue
		}

		if v.Title == "" {
			v.Title = v.Name
		}

		if v.VoteCount < 2 && v.Popularity < 1.0 {
			slog.Debug("Excluded", "title", v.Title, "voteCount", v.VoteCount, "popularity", v.Popularity)
			continue
		}

		if v.ReleaseDate == "" {
			v.ReleaseDate = v.FirstAirDate
		}

		if len(v.ReleaseDate) >= 4 {
			v.ReleaseDate = v.ReleaseDate[:4]
		}

		cover := ""
		if v.PosterPath != "" {
			cover = "https://image.tmdb.org/t/p/w1280" + v.PosterPath
		}

		backdrop := ""
		if v.BackdropPath != "" {
			backdrop = "https://image.tmdb.org/t/p/w1280" + v.BackdropPath
		}

		originalTitle := v.OriginalTitle
		if originalTitle == "" {
			originalTitle = v.OriginalName
		}

		results = append(results, model.SearchResult{
			Service:        "TMDB",
			Name:           util.NormalizeString(v.Title),
			Url:            fmt.Sprintf("tmdb.org/%s/%d", v.MediaType, v.ID),
			Cover:          cover,
			ProductionYear: v.ReleaseDate,
			Description:    v.Overview,
			TMDB: &model.TMDBInfo{
				ID:               v.ID,
				MediaType:        v.MediaType,
				OriginalTitle:    originalTitle,
				OriginalLanguage: v.OriginalLanguage,
				OriginCountry:    v.OriginCountry,
				GenreIDs:         v.GenreIDs,
				Popularity:       v.Popularity,
				VoteAverage:      v.VoteAverage,
				VoteCount:        v.VoteCount,
				Backdrop:         backdrop,
				Adult:            v.Adult,
				Softcore:         v.Softcore,
				Video:            v.Video,
				BsonID:           v.BsonID,
			},
		})
	}

	return results, nil
}
