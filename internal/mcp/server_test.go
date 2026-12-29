package mcp

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/malpa222/qlink/internal/add"
	"github.com/malpa222/qlink/internal/graph"
	"github.com/malpa222/qlink/internal/link"
	"github.com/malpa222/qlink/internal/record"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestImpactTool(t *testing.T) {
	session := connectTestClient(t)
	call := func(name string, limit ...int) *mcp.CallToolResult {
		t.Helper()
		args := map[string]any{"name": name}
		if len(limit) > 0 {
			args["limit"] = limit[0]
		}
		result, err := session.CallTool(t.Context(), &mcp.CallToolParams{
			Name: "impact", Arguments: args,
		})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !call(" ").IsError {
		t.Error("impact accepted a blank name")
	}
	if got := call("missing"); got.IsError || !reflect.DeepEqual(got.StructuredContent, []any{}) {
		t.Fatalf("want empty neighbors, got %+v", got)
	}
	for _, title := range []string{"Use Git", "Use SVN"} {
		if _, err := add.Add(add.Input{Title: title, Status: "accepted", Consequences: "Retain history."}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := link.Link(link.Input{Source: "use-git", Target: "use-svn", Type: record.Supersedes}); err != nil {
		t.Fatal(err)
	}
	want := []any{map[string]any{"source": "use-git", "relationship": "SUPERSEDES", "target": "use-svn"}}
	for _, name := range []string{"use-git", "use-svn"} {
		if got := call(name); got.IsError || !reflect.DeepEqual(got.StructuredContent, want) {
			t.Errorf("impact(%q): got %+v, want %v", name, got, want)
		}
	}

	for _, title := range []string{"Use CVS", "Use RCS"} {
		if _, err := add.Add(add.Input{Title: title, Status: "accepted", Consequences: "Retain history."}); err != nil {
			t.Fatal(err)
		}
	}
	for _, edge := range [][2]string{{"use-svn", "use-cvs"}, {"use-cvs", "use-rcs"}} {
		if _, err := link.Link(link.Input{Source: edge[0], Target: edge[1], Type: record.Supersedes}); err != nil {
			t.Fatal(err)
		}
		want = append(want, map[string]any{"source": edge[0], "relationship": "SUPERSEDES", "target": edge[1]})
	}
	if got := call("use-git"); !reflect.DeepEqual(got.StructuredContent, want[:1]) {
		t.Errorf("default impact should stop after one hop, got %+v", got)
	}
	for limit, count := range map[int]int{1: 1, 2: 2, 0: 3} {
		if got := call("use-git", limit); got.IsError || !reflect.DeepEqual(got.StructuredContent, want[:count]) {
			t.Errorf("impact limit %d: got %+v, want %v", limit, got, want[:count])
		}
	}
	if !call("use-git", -1).IsError {
		t.Error("impact accepted a negative limit")
	}
}

func TestADRTools(t *testing.T) {
	ctx := t.Context()
	session := connectTestClient(t)
	call := func(name string, args map[string]any) *mcp.CallToolResult {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	check := func(result *mcp.CallToolResult, want string) {
		t.Helper()
		data, err := json.Marshal(result.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		var got, expected any
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		if result.IsError || !reflect.DeepEqual(got, expected) {
			t.Fatalf("got %s (error: %t), want %s", data, result.IsError, want)
		}
	}

	check(call("scopes", nil), `{"scopes":{}}`)

	if err := os.WriteFile("qlink.yaml", []byte("scopes:\n  api:\n    patterns: ['apps/api/**/*']\n"), 0600); err != nil {
		t.Fatal(err)
	}

	check(call("scopes", nil), `{"scopes":{"api":{"patterns":["apps/api/**/*"]}}}`)

	lookup := map[string]any{"name": "use-git"}
	check(call("list", nil), `[]`)
	if !call("read", lookup).IsError {
		t.Error("missing ADR returned successfully")
	}
	if !call("read", map[string]any{"name": " "}).IsError {
		t.Error("blank name accepted")
	}
	draft := map[string]any{
		"title":        "Use Git",
		"status":       "accepted",
		"context":      "Track changes",
		"decision":     "Commit ADRs",
		"consequences": "Retain history.",
		"related":      []string{"unknown"},
		"tags":         []string{"vcs", "tools"},
		"scopes":       []string{"api"},
	}
	for _, field := range []string{"status", "consequences"} {
		value := draft[field]
		delete(draft, field)
		if !call("add", draft).IsError {
			t.Fatalf("accepted ADR without %s", field)
		}
		draft[field] = value
	}
	check(call("add", draft), `{"name":"use-git"}`)
	if !call("add", draft).IsError {
		t.Error("duplicate ADR name accepted")
	}
	result := call("read", lookup)
	adr, ok := result.StructuredContent.(map[string]any)
	if !ok || adr["created_at"] == nil || adr["modified_at"] == nil {
		t.Fatalf("read returned no timestamps: %+v", result)
	}
	check(result, fmt.Sprintf(`{"name":"use-git","content":{"title":"Use Git","tags":["vcs","tools"],"scopes":["api"],"status":"accepted","context":"Track changes","decision":"Commit ADRs","consequences":"Retain history."},"created_at":%v,"modified_at":%v}`, adr["created_at"], adr["modified_at"]))
	check(call("list", nil), fmt.Sprintf(`[{"name":"use-git","created_at":0,"modified_at":%v,"content":{"tags":["vcs","tools"],"scopes":["api"],"title":"","context":"","decision":""}}]`, adr["modified_at"]))
	check(call("list", map[string]any{"limit": 0}), `[]`)
	check(call("add", map[string]any{
		"title":        "Publish ADRs",
		"status":       "proposed",
		"context":      "Share decisions",
		"decision":     "Publish from Git",
		"consequences": "Readers need repository access.",
		"related":      []string{"use-git", "unknown", "use-git"},
	}), `{"name":"publish-adrs"}`)
	linked := call("read", map[string]any{"name": "publish-adrs"})
	linkedADR, ok := linked.StructuredContent.(map[string]any)
	content, _ := linkedADR["content"].(map[string]any)
	if content["status"] != "proposed" || content["consequences"] != "Readers need repository access." {
		t.Errorf("read linked ADR: missing status or consequences in %+v", content)
	}
	if linked.IsError || !ok || !reflect.DeepEqual(linkedADR["related"], []any{
		map[string]any{"type": "RELATED_TO", "target": "use-git"},
	}) {
		t.Errorf("read linked ADR: got %+v, want one RELATED_TO link to use-git", linked)
	}
	link := map[string]any{"source": "use-git", "target": "publish-adrs", "type": "SUPERSEDES"}
	for range 2 {
		check(call("link", link), `{"type":"SUPERSEDES","target":"publish-adrs"}`)
	}
	custom := map[string]any{"source": "use-git", "target": "publish-adrs", "type": "references"}
	check(call("link", custom), `{"type":"references","target":"publish-adrs"}`)
	check(call("unlink", custom), `{"type":"references","target":"publish-adrs"}`)
	if !call("unlink", custom).IsError {
		t.Error("unlink accepted an already removed relationship")
	}
	check(call("read", lookup), fmt.Sprintf(`{"name":"use-git","content":{"title":"Use Git","tags":["vcs","tools"],"scopes":["api"],"status":"accepted","context":"Track changes","decision":"Commit ADRs","consequences":"Retain history."},"created_at":%v,"modified_at":%v,"related":[{"type":"SUPERSEDES","target":"publish-adrs"}]}`, adr["created_at"], adr["modified_at"]))
	check(call("unlink", link), `{"type":"SUPERSEDES","target":"publish-adrs"}`)
	check(call("impact", lookup), `[{"source":"publish-adrs","relationship":"RELATED_TO","target":"use-git"}]`)
	if !call("link", map[string]any{"source": "use-git", "target": "missing", "type": "RELATED_TO"}).IsError {
		t.Error("link to missing ADR accepted")
	}

	if !call("search", map[string]any{"tags": []string{"vcs"}}).IsError {
		t.Error("search without a phrase accepted")
	}
	check(call("search", map[string]any{"phrase": "publish", "scopes": []string{"api"}}), `[]`)
	check(call("search", map[string]any{"phrase": "publish", "tags": []string{"vcs"}}), `[]`)
	check(call("search", map[string]any{"phrase": "git", "tags": []string{" "}}), `[]`)
	search := call("search", map[string]any{"phrase": "title:git", "tags": []string{"vcs"}})
	var hits []struct {
		Name  string  `json:"name"`
		Score float64 `json:"score"`
	}
	data, err := json.Marshal(search.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &hits); err != nil || search.IsError || len(hits) != 1 || hits[0].Name != "use-git" || hits[0].Score <= 0 {
		t.Fatalf("expected one scored title match for use-git, got %s (%v)", data, err)
	}
	check(call("search", map[string]any{"phrase": "git", "limit": 0}), `[]`)
	if !call("search", map[string]any{"phrase": "git^"}).IsError {
		t.Error("invalid search query accepted")
	}
}

func connectTestClient(t *testing.T) *mcp.ClientSession {
	t.Helper()
	t.Chdir(t.TempDir())
	t.Setenv("RELATE_SNAPSHOT_FORMAT", "")
	t.Setenv("RELATE_MARKDOWN_BODY_PROPERTIES", "")
	if err := graph.Init(); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	server, err := newServer().Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := server.Close(); err != nil {
			t.Error(err)
		}
	})
	client := mcp.NewClient(&mcp.Implementation{Name: "test-agent", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Error(err)
		}
	})
	return session
}
