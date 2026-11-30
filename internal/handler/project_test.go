package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/reearth/reearth-cms-mcp/internal/cms"
)

const apiKeyValue = "key-value-0123456789"

const projectJSON = `{"id":"01k0000000000000000000p001","workspaceId":"01k0000000000000000000w001","name":"Proj","alias":"proj","description":"","license":"","readme":"",` +
	`"createdAt":"2025-01-01T00:00:00Z","updatedAt":"2025-01-01T00:00:00Z",` +
	`"accessibility":{"visibility":"private","apiKeys":[{"id":"01k0000000000000000000k001","name":"reader","key":"` + apiKeyValue + `","publication":{"publicAssets":true,"publicModels":[]}}]}}`

func newTestHandler(t *testing.T) *Handler {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && !strings.HasSuffix(r.URL.Path, "/projects") {
			_, _ = w.Write([]byte(projectJSON))
			return
		}
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"projects":[` + projectJSON + `],"page":1,"perPage":10,"totalCount":1}`))
			return
		}
		_, _ = w.Write([]byte(projectJSON))
	}))
	t.Cleanup(srv.Close)
	h, err := New(Config{Token: "t", BaseURL: srv.URL, WorkspaceID: "w1"})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func text(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res.IsError {
		t.Fatalf("tool returned an error: %s", res.Content[0].(*mcp.TextContent).Text)
	}
	return res.Content[0].(*mcp.TextContent).Text
}

func assertKeyValueHidden(t *testing.T, out string) {
	t.Helper()
	if strings.Contains(out, apiKeyValue) {
		t.Fatalf("tool result contains the raw API key: %s", out)
	}
	for _, keep := range []string{`"01k0000000000000000000k001"`, `"reader"`} {
		if !strings.Contains(out, keep) {
			t.Errorf("tool result lost %s: %s", keep, out)
		}
	}
}

func TestGetProjectHidesAPIKeyValues(t *testing.T) {
	res, _, err := newTestHandler(t).GetProject(context.Background(), nil, GetProjectArgs{ProjectID: "p1"})
	if err != nil {
		t.Fatal(err)
	}
	assertKeyValueHidden(t, text(t, res))
}

func TestListProjectsHidesAPIKeyValues(t *testing.T) {
	res, _, err := newTestHandler(t).ListProjects(context.Background(), nil, ListProjectsArgs{})
	if err != nil {
		t.Fatal(err)
	}
	assertKeyValueHidden(t, text(t, res))
}

func TestUpdateProjectHidesAPIKeyValues(t *testing.T) {
	res, _, err := newTestHandler(t).UpdateProject(context.Background(), nil, UpdateProjectArgs{ProjectID: "p1", Name: "x"})
	if err != nil {
		t.Fatal(err)
	}
	assertKeyValueHidden(t, text(t, res))
}

func TestWithoutAPIKeyValuesKeepsInput(t *testing.T) {
	p := cms.Project{Accessibility: cms.Accessibility{ApiKeys: []cms.ApiKey{{Name: "reader", Key: apiKeyValue}}}}
	for range 2 {
		if got := withoutAPIKeyValues(p).Accessibility.ApiKeys[0].Key; got != "" {
			t.Fatalf("key value kept: %q", got)
		}
	}
	if p.Accessibility.ApiKeys[0].Key != apiKeyValue {
		t.Fatalf("input project changed: %q", p.Accessibility.ApiKeys[0].Key)
	}
}
