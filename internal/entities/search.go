package entities

type MediaType string

const (
	MediaTypeSeries MediaType = "series"
//	MediaTypeMovie  MediaType = "movie"
//	MediaTypeMusic  MediaType = "music"
)

type SearchResult struct {
	Type   MediaType `json:"type"`
	Series *Series   `json:"series,omitempty"`
//	Movie  *Movie    `json:"movie,omitempty"`
//	Music  *Music    `json:"music,omitempty"`
}

func NewSeriesResult(s *Series) *SearchResult {
	return &SearchResult{
		Type:   MediaTypeSeries,
		Series: s,
	}
}