package responses

import "time"

// AllowedToolCallers selects direct calls, programmatic calls, or both.
type AllowedToolCallers = []string

const (
	ToolCallerDirect       = "direct"
	ToolCallerProgrammatic = "programmatic"
)

type ProgrammaticToolCallingTool struct {
	Type ToolType `json:"type"`
}

type ProgramToolCaller struct {
	CallerID string `json:"caller_id"`
	Type     string `json:"type"`
}

// ProgramOutputItem and ProgramResultOutputItem can be replayed as inputs.
type ProgramOutputItem struct {
	CallID      string         `json:"call_id"`
	Code        string         `json:"code"`
	Fingerprint string         `json:"fingerprint"`
	ID          string         `json:"id"`
	Type        OutputItemType `json:"type"`
}

type ProgramResultOutputItem struct {
	CallID string         `json:"call_id"`
	ID     string         `json:"id"`
	Result string         `json:"result"`
	Status Status         `json:"status"`
	Type   OutputItemType `json:"type"`
}

type PromptCacheOptions struct {
	Mode *string `json:"mode,omitempty"`
	TTL  *string `json:"ttl,omitempty"`
}

type PromptCacheBreakpoint struct {
	Mode string `json:"mode"`
}

type FetchURLToolFilters struct {
	SnapshotAsOf *time.Time `json:"snapshot_as_of,omitempty"`
}

type FinanceResult struct {
	Category string   `json:"category"`
	Content  string   `json:"content"`
	Sources  []string `json:"sources,omitempty"`
	Tickers  []string `json:"tickers,omitempty"`
}

type FinanceResultsOutputItem struct {
	Categories []string        `json:"categories,omitempty"`
	Results    []FinanceResult `json:"results"`
	Tickers    []string        `json:"tickers,omitempty"`
	Type       OutputItemType  `json:"type"`
}

type PeopleSearchResultsOutputItem struct {
	Queries []string       `json:"queries,omitempty"`
	Results []SearchResult `json:"results,omitempty"`
	Type    OutputItemType `json:"type"`
}
