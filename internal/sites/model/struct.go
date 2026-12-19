package model

type Module interface {
	// static
	Name() string
	Languages() Languages

	// searches module and returns all results,
	// also expected rest of functions
	//
	// this may not be the most memory efficient
	// approach, but in this scale its not really important
	Search(term string) ([]SearchResult, error)
	Seasons(result SearchResult) ([]Season, error)
	Episodes(season Season) ([]Episode, error)
	Streams(episode Episode) ([]Stream, error)
	Download(stream Stream) error
}

type Languages struct {
	Subbed []string
	Dubbed []string
}

type Score struct {
	Score   float64 `json:"score"`
	Query   string  `json:"query"`
	Url     string  `json:"url"`
	Service string  `json:"service"`
}

type SearchResult struct {
	Service string `json:"service"`
	Name    string `json:"name"`

	Url            string             `json:"url"`
	Description    string             `json:"description"`
	Cover          string             `json:"cover"`
	CoverPath      string             `json:"coverPath"`
	ProductionYear string             `json:"productionYear"`
	Score          map[string][]Score `json:"scores"`

	// only set for results coming from the tmdb search
	TMDB *TMDBInfo `json:"tmdb,omitempty"`
}

type TMDBInfo struct {
	ID               int      `json:"id"`
	MediaType        string   `json:"mediaType"`
	OriginalTitle    string   `json:"originalTitle"`
	OriginalLanguage string   `json:"originalLanguage"`
	OriginCountry    []string `json:"originCountry"`
	GenreIDs         []int    `json:"genreIds"`
	Popularity       float64  `json:"popularity"`
	VoteAverage      float64  `json:"voteAverage"`
	VoteCount        int      `json:"voteCount"`
	Backdrop         string   `json:"backdrop"`
	Adult            bool     `json:"adult"`
	Softcore         bool     `json:"softcore"`
	Video            bool     `json:"video"`
	BsonID           string   `json:"bsonId"`
}

type Season struct {
	Service string `json:"service"`
	Name    string `json:"name"`

	Url         string `json:"url"`
	SeasonNum   string `json:"seasonNum"`
	SeasonLabel string `json:"seasonLabel"`
}

type Episode struct {
	Service string `json:"service"`
	Name    string `json:"name"`

	SeasonNum string `json:"seasonNum"`

	Url                     string `json:"url"`
	EpisodeTitle            string `json:"episodeTitle"`
	EpisodeAlternativeTitle string `json:"episodeAltTitle"`
	EpisodeNum              string `json:"episodeNum"`
}

type Stream struct {
	Service string `json:"service"`
	Name    string `json:"name"`

	SeasonNum               string `json:"seasonNum"`
	EpisodeTitle            string `json:"episodeTitle"`
	EpisodeAlternativeTitle string `json:"episodeAltTitle"`
	EpisodeNum              string `json:"episodeNum"`

	Url      string `json:"url"`
	Hoster   string `json:"hoster"`
	Language string `json:"language"`
}
