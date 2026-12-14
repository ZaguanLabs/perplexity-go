package perplexity_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/ZaguanLabs/perplexity-go/perplexity"
	"github.com/ZaguanLabs/perplexity-go/perplexity/decisions"
	"github.com/ZaguanLabs/perplexity-go/perplexity/monitors"
	"github.com/ZaguanLabs/perplexity-go/perplexity/responses"
)

func checkWire(t *testing.T, data string, target any) {
	t.Helper()
	if err := json.Unmarshal([]byte(data), target); err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(target)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if json.Unmarshal([]byte(data), &a) != nil || json.Unmarshal(got, &b) != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("round trip changed %s to %s", data, got)
	}
}

func TestAgentResponseWire(t *testing.T) {
	var request responses.CreateParams
	checkWire(t, `{"input":[{"role":"user","content":[{"type":"input_text","text":"read","prompt_cache_breakpoint":{"mode":"explicit"}}]}],"prompt_cache_options":{"mode":"explicit","ttl":"5m"},"reasoning":{"effort":"max"},"tools":[{"type":"programmatic_tool_calling"},{"type":"function","name":"read","allowed_callers":["programmatic"],"output_schema":{"type":"string"}},{"type":"fetch_url","allowed_callers":["direct"],"filters":{"snapshot_as_of":"2026-01-02T03:04:05Z"}},{"type":"web_search","max_results":3,"filters":{"snapshot_as_of":"2026-01-02T03:04:05Z"}},{"type":"people_search","max_tokens":5,"max_tokens_per_page":2}]}`, &request)
	if _, ok := request.Tools[0].AsProgrammaticToolCalling(); !ok {
		t.Fatal("missing Code Mode tool")
	}
	const program = `{"type":"program","call_id":"c","code":"read()","fingerprint":"f","id":"p"}`
	const result = `{"type":"program_output","call_id":"c","id":"r","status":"completed","result":"ok"}`
	for _, item := range []string{program, result} {
		var input responses.InputItem
		checkWire(t, item, &input)
		var output responses.OutputItem
		checkWire(t, item, &output)
	}
	var response responses.CreateResponse
	if err := json.Unmarshal([]byte(`{"output":[`+program+`,`+result+`,{"type":"function_call","caller":{"type":"program","caller_id":"c"}},{"type":"finance_results","results":[{"category":"news","content":"ok"}]},{"type":"people_search_results","queries":["Ada"]}],"usage":{"tool_calls_details":{"read":{"duration_ms":0}},"cost":{"tool_calls_cost_details":{"read":0.1}},"output_tokens_details":{"reasoning_tokens":8}}}`), &response); err != nil {
		t.Fatal(err)
	}
	prog, _ := response.Output[0].AsProgram()
	out, _ := response.Output[1].AsProgramResult()
	call, _ := response.Output[2].AsFunctionCall()
	finance, _ := response.Output[3].AsFinanceResults()
	people, _ := response.Output[4].AsPeopleSearchResults()
	if prog == nil || out == nil || call == nil || finance == nil || people == nil || call.Caller == nil || prog.CallID != call.Caller.CallerID || out.Result != "ok" || finance.Results[0].Content != "ok" || people.Queries[0] != "Ada" {
		t.Fatalf("output: %+v", response.Output)
	}
	u := response.Usage
	if u.ToolCallsDetails["read"].DurationMS == nil || u.Cost.ToolCallsCostDetails["read"] != 0.1 || u.OutputTokensDetails.ReasoningTokens != 8 {
		t.Fatalf("usage: %+v", u)
	}
}

func TestAgentMonitorWire(t *testing.T) {
	var req monitors.CreateMonitorRequest
	checkWire(t, `{"name":"agent","allow_backfill":false,"schedule":{"type":"interval","interval":"1d"},"targets":[{"type":"agent","input":"Track this","profile":{"id":"a","type":"custom"},"filters":{"include_domains":[]}},{"type":"page","url":"https://example.org","judge":{"threshold":0}}]}`, &req)
	if req.Targets[0].AgentTargetRequest == nil || req.Targets[1].PageTargetRequest.Judge == nil {
		t.Fatal("missing typed monitor target")
	}
	var target monitors.MonitorTarget
	checkWire(t, `{"type":"agent","input":"Track this","filters":{"include_domains":[],"exclude_domains":[],"freshness":[]}}`, &target)
	var change monitors.MonitorChange
	checkWire(t, `{"type":"agent_update","id":"x","confidence":0.95,"text":"Changed","title":"Update","sources":[{"url":"https://example.org"}]}`, &change)
	var event monitors.MonitorEvent
	if err := json.Unmarshal([]byte(`{"type":"monitor.created","id":"e","data":{}}`), &event); err != nil || event.CreatedEvent == nil || target.AgentTarget == nil || change.AgentUpdateChange == nil {
		t.Fatalf("typed monitor variants: %v", err)
	}
	target.PageTarget = &monitors.MonitorPageTarget{}
	if _, err := json.Marshal(target); err == nil {
		t.Fatal("ambiguous target accepted")
	}
}

func TestWebGroundedDecisions(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.URL.Path != "/v1/decisions" || json.NewDecoder(r.Body).Decode(&body) != nil || body["mode"] != "web_grounding" || body["max_staleness"] != float64(0) {
			t.Errorf("request: %s %v", r.URL, body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"fetched_results":[{"title":"t","snippet":"s","url":"u"}],"search_results":[{"date":"2026-12-01","title":"t","snippet":"s","url":"u"}]}`))
	}))
	defer server.Close()
	client, err := perplexity.NewClient("test", perplexity.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	mode, stale := "web_grounding", 0
	result, err := client.Decisions.Create(context.Background(), &decisions.DecisionsRequest{Mode: &mode, MaxStaleness: &stale, Model: "test", State: "question", Questions: map[string]decisions.DecisionQuestion{}})
	if err != nil || len(result.FetchedResults) != 1 || len(result.SearchResults) != 1 || result.SearchResults[0].Date == nil {
		t.Fatalf("result %v: %v", result, err)
	}
}
