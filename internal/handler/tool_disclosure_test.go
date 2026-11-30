package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/reearth/reearth-cms-mcp/internal/cms"
)

type class string

const (
	classNone          class = "none"
	classContent       class = "content"
	classPrivateURL    class = "private-url"
	classSecretRemoved class = "secret-removed"
)

type toolOutput struct {
	result  reflect.Type
	class   class
	removed []string
	opaque  bool
}

func result[R any](field string) reflect.Type {
	f, ok := reflect.TypeFor[R]().FieldByName(field)
	if !ok {
		panic(reflect.TypeFor[R]().String() + " has no field " + field)
	}
	return f.Type
}

var projectKeyValue = []string{"accessibility.apiKeys[].key"}

var toolOutputs = map[string]toolOutput{
	"comment_to_asset":          {class: classNone},
	"comment_to_item":           {class: classNone},
	"copy_model":                {result: result[cms.ModelCopyResponse]("JSON200"), class: classContent},
	"create_asset":              {result: result[cms.AssetCreateResponse]("JSON200"), class: classPrivateURL},
	"create_field":              {result: result[cms.FieldCreateResponse]("JSON200"), class: classContent},
	"create_group":              {result: result[cms.GroupCreateResponse]("JSON201"), class: classContent},
	"create_item":               {result: result[cms.ItemCreateResponse]("JSON200"), class: classContent},
	"create_model":              {result: result[cms.ModelCreateResponse]("JSON200"), class: classContent},
	"delete_asset":              {class: classNone},
	"delete_asset_comment":      {class: classNone},
	"delete_field":              {class: classNone},
	"delete_group":              {class: classNone},
	"delete_item":               {class: classNone},
	"delete_item_comment":       {class: classNone},
	"delete_model":              {class: classNone},
	"get_asset":                 {result: result[cms.AssetGetResponse]("JSON200"), class: classPrivateURL},
	"get_group":                 {result: result[cms.GroupGetResponse]("JSON200"), class: classContent},
	"get_item":                  {result: result[cms.ItemGetResponse]("JSON200"), class: classContent},
	"get_items_as_csv":          {class: classContent, opaque: true},
	"get_items_as_geojson":      {class: classContent, opaque: true},
	"get_model":                 {result: result[cms.ModelGetResponse]("JSON200"), class: classContent},
	"get_model_metadata_schema": {result: result[cms.MetadataSchemaByModelAsJSONResponse]("JSON200"), class: classContent},
	"get_model_schema":          {result: result[cms.SchemaByModelAsJSONResponse]("JSON200"), class: classContent},
	"get_project":               {result: result[cms.ProjectGetResponse]("JSON200"), class: classSecretRemoved, removed: projectKeyValue},
	"list_asset_comments":       {result: result[cms.AssetCommentListResponse]("JSON200"), class: classContent},
	"list_assets":               {result: result[cms.AssetFilterResponse]("JSON200"), class: classPrivateURL},
	"list_groups":               {result: result[cms.GroupFilterResponse]("JSON200"), class: classContent},
	"list_item_comments":        {result: result[cms.ItemCommentListResponse]("JSON200"), class: classContent},
	"list_items":                {result: result[cms.ItemFilterResponse]("JSON200"), class: classContent},
	"list_models":               {result: result[cms.ModelFilterResponse]("JSON200"), class: classContent},
	"list_projects":             {result: result[cms.ProjectFilterResponse]("JSON200"), class: classSecretRemoved, removed: []string{"projects[].accessibility.apiKeys[].key"}},
	"publish_asset":             {class: classNone},
	"publish_item":              {result: result[cms.ItemPublishResponse]("JSON200"), class: classContent},
	"unpublish_asset":           {class: classNone},
	"update_asset_comment":      {class: classNone},
	"update_field":              {result: result[cms.FieldUpdateResponse]("JSON200"), class: classContent},
	"update_group":              {result: result[cms.GroupUpdateResponse]("JSON200"), class: classContent},
	"update_item":               {result: result[cms.ItemUpdateResponse]("JSON200"), class: classContent},
	"update_item_comment":       {class: classNone},
	"update_model":              {result: result[cms.ModelUpdateResponse]("JSON200"), class: classContent},
	"update_project":            {result: result[cms.ProjectUpdateResponse]("JSON200"), class: classSecretRemoved, removed: projectKeyValue},
}

var sensitiveName = regexp.MustCompile(`(?i)key|token|secret|password|email|url|value|credential|auth|bearer|signature|cookie|session|private`)

var pinnedTypes = []reflect.Type{reflect.TypeFor[cms.ApiKey](), reflect.TypeFor[cms.Accessibility]()}

var marshalerType = reflect.TypeFor[json.Marshaler]()

func sensitivePaths(t reflect.Type) []string {
	var paths []string
	var walk func(t reflect.Type, prefix string, seen []reflect.Type, pin bool)
	walk = func(t reflect.Type, prefix string, seen []reflect.Type, pin bool) {
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Implements(marshalerType) || reflect.PointerTo(t).Implements(marshalerType) || slices.Contains(seen, t) {
			return
		}
		switch t.Kind() {
		case reflect.Slice, reflect.Array:
			walk(t.Elem(), prefix+"[]", seen, pin)
		case reflect.Map:
			walk(t.Elem(), prefix+"{}", seen, pin)
		case reflect.Struct:
			seen = append(seen, t)
			pin = pin || slices.Contains(pinnedTypes, t)
			for f := range t.Fields() {
				name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
				if name == "-" || !f.IsExported() {
					continue
				}
				if name == "" && f.Anonymous {
					walk(f.Type, prefix, seen, pin)
					continue
				}
				if name == "" {
					name = f.Name
				}
				path := name
				if prefix != "" {
					path = prefix + "." + name
				}
				if pin || sensitiveName.MatchString(name) {
					paths = append(paths, path)
				}
				walk(f.Type, path, seen, pin)
			}
		}
	}
	walk(t, "", nil, false)
	slices.Sort(paths)
	return slices.Compact(paths)
}

type snapshotEntry struct {
	Class class             `json:"class"`
	Paths map[string]string `json:"paths,omitempty"`
}

func registeredTools(t *testing.T) []string {
	t.Helper()
	h, err := New(Config{Token: "t", BaseURL: "http://127.0.0.1:1", WorkspaceID: "w1"})
	if err != nil {
		t.Fatal(err)
	}
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	Register(server, h)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	var names []string
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	return names
}

func TestEveryToolOutputIsClassified(t *testing.T) {
	registered := registeredTools(t)
	for _, name := range registered {
		if _, ok := toolOutputs[name]; !ok {
			t.Errorf("tool %q is registered but has no entry in toolOutputs", name)
		}
	}
	for name := range toolOutputs {
		if !slices.Contains(registered, name) {
			t.Errorf("toolOutputs has %q, which is not registered", name)
		}
	}
}

func TestToolOutputSnapshot(t *testing.T) {
	snapshot := map[string]snapshotEntry{}
	for name, out := range toolOutputs {
		if (out.result == nil) != (out.class == classNone || out.opaque) {
			t.Errorf("%s: a result type is required unless the class is none or the output is opaque", name)
		}
		entry := snapshotEntry{Class: out.class}
		if out.result != nil {
			entry.Paths = map[string]string{}
			for _, p := range sensitivePaths(out.result) {
				entry.Paths[p] = "returned"
			}
		}
		for _, p := range out.removed {
			if _, ok := entry.Paths[p]; !ok {
				t.Errorf("%s: removed path %q is not in its result type", name, p)
			}
			entry.Paths[p] = "removed"
		}
		if (out.class == classSecretRemoved) != (len(out.removed) > 0) {
			t.Errorf("%s: class %q does not match its removed paths %v", name, out.class, out.removed)
		}
		snapshot[name] = entry
	}
	got, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')

	const file = "testdata/tool_disclosure.snapshot.json"
	if os.Getenv("UPDATE_DISCLOSURE") == "1" {
		if os.Getenv("CI") == "true" {
			t.Fatal("UPDATE_DISCLOSURE must not be set in CI")
		}
		if err := os.WriteFile(file, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("tool outputs differ from %s; review the change, then rerun with UPDATE_DISCLOSURE=1 to accept it:\n%s", file, got)
	}
}
