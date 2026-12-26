package search

import (
	"encoding/json"
	"time"

	"github.com/ZaguanLabs/perplexity-go/perplexity/chat"
)

type Query struct {
	Text  *string
	Texts []string
}

func (q Query) MarshalJSON() ([]byte, error) {
	if q.Text != nil {
		return json.Marshal(*q.Text)
	}
	if q.Texts == nil {
		return []byte("null"), nil
	}
	return json.Marshal(q.Texts)
}

func (q *Query) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*q = Query{}
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		q.Text = &text
		q.Texts = nil
		return nil
	}
	var texts []string
	if err := json.Unmarshal(data, &texts); err != nil {
		return err
	}
	q.Text = nil
	q.Texts = texts
	return nil
}

// SearchParams contains parameters for creating a search request.
type SearchParams struct {
	Query        Query      `json:"query"`
	SnapshotAsOf *time.Time `json:"snapshot_as_of,omitempty"`

	// Country for search localization (optional).
	Country   *string  `json:"country,omitempty"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`

	// DisplayServerTime includes server time in response (optional).
	DisplayServerTime *bool `json:"display_server_time,omitempty"`

	// MaxResults is the maximum number of results to return (optional).
	MaxResults *int `json:"max_results,omitempty"`

	// MaxTokens is the maximum tokens per result (optional).
	MaxTokens *int `json:"max_tokens,omitempty"`

	// MaxTokensPerPage is the maximum tokens per page (optional).
	MaxTokensPerPage *int `json:"max_tokens_per_page,omitempty"`

	LastUpdatedAfterFilter *string `json:"last_updated_after_filter,omitempty"`

	LastUpdatedBeforeFilter *string `json:"last_updated_before_filter,omitempty"`

	// SearchAfterDateFilter filters results after this date (optional).
	SearchAfterDateFilter *string `json:"search_after_date_filter,omitempty"`

	// SearchBeforeDateFilter filters results before this date (optional).
	SearchBeforeDateFilter *string `json:"search_before_date_filter,omitempty"`

	// SearchContextSize controls how much content is retrieved per result (optional).
	SearchContextSize *chat.SearchContextSize `json:"search_context_size,omitempty"`

	// SearchDomainFilter limits search to specific domains (optional).
	SearchDomainFilter []string `json:"search_domain_filter,omitempty"`

	// SearchLanguageFilter filters by language (optional).
	SearchLanguageFilter []string `json:"search_language_filter,omitempty"`

	// SearchMode specifies the search mode (optional).
	SearchMode *chat.SearchMode `json:"search_mode,omitempty"`

	// SearchRecencyFilter filters by recency (optional).
	SearchRecencyFilter *chat.SearchRecencyFilter `json:"search_recency_filter,omitempty"`

	// SearchType selects general web, fast, or people search (optional).
	SearchType *SearchType `json:"search_type,omitempty"`
}

type SearchType string

const (
	SearchTypeWeb    SearchType = "web"
	SearchTypeFast   SearchType = "fast"
	SearchTypePeople SearchType = "people"
)

// QueryString sets a single query string.
func (p *SearchParams) QueryString(query string) {
	p.Query = Query{Text: &query}
}

// QueryStrings sets multiple query strings.
func (p *SearchParams) QueryStrings(queries []string) {
	p.Query = Query{Texts: queries}
}
