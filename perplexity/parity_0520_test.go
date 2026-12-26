package perplexity_test

import (
	"github.com/ZaguanLabs/perplexity-go/perplexity/chat"
	"github.com/ZaguanLabs/perplexity-go/perplexity/models"
	"github.com/ZaguanLabs/perplexity-go/perplexity/responses"
	"github.com/ZaguanLabs/perplexity-go/perplexity/search"
	"github.com/ZaguanLabs/perplexity-go/perplexity/webcontext"
	"testing"
)

func TestSearchContextAndPricing0520(t *testing.T) {
	var request search.SearchParams
	checkWire(t, `{"query":"coffee","latitude":0,"longitude":-3.1,"search_context_size":"full"}`, &request)
	if *request.SearchContextSize != chat.SearchContextSizeFull {
		t.Fatal("missing full context")
	}
	checkWire(t, `{"urls":["https://example.org"],"markdown":{"inline_links":false},"highlights":{"query":"topic","subqueries":[]}}`, &webcontext.ContextRequest{})
	checkWire(t, `{"id":"test","owned_by":"test","created":1,"object":"model","pricing":{"input":0.2,"output":0.5,"unit":"usd_per_1m_tokens","cache_read":0,"cache_write":0.4}}`, &models.Model{})
}

func TestBrowserAndSandbox0520(t *testing.T) {
	var tool responses.Tool
	checkWire(t, `{"type":"browser","allowed_callers":["programmatic"]}`, &tool)
	if b, ok := tool.AsBrowser(); !ok || b.Type != responses.ToolTypeBrowser {
		t.Fatal("missing browser")
	}
	checkWire(t, `null`, &responses.RequireApproval{})
	var event responses.StreamEvent
	checkWire(t, `{"type":"response.sandbox.created","sequence_number":1,"container_id":"c","domain":"example.test"}`, &event)
	if c, ok := event.AsSandboxCreated(); !ok || c.ContainerID != "c" {
		t.Fatal("missing container")
	}
	checkWire(t, `{"type":"response.sandbox.results","sequence_number":2,"call_id":"call","code":"pwd","language":"bash","status":"completed","results":[{"duration_ms":42,"exit_code":0,"status":"completed","stdout":"/work","stderr":""}]}`, &event)
	if r, ok := event.AsSandboxResults(); !ok || r.Results[0].Stdout != "/work" {
		t.Fatal("missing results")
	}
}
