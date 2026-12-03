package twitterviewer

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type spec struct {
	Paths      map[string]map[string]operation `json:"paths"`
	Components struct {
		Schemas map[string]struct {
			Properties map[string]any `json:"properties"`
			Enum       []string       `json:"enum"`
		} `json:"schemas"`
	} `json:"components"`
}

type operation struct {
	ID         string   `json:"operationId"`
	Tags       []string `json:"tags"`
	Parameters []struct {
		Name string `json:"name"`
		In   string `json:"in"`
	} `json:"parameters"`
}

func loadSpec(t *testing.T) spec {
	t.Helper()
	data, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var s spec
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSpecCopyMatchesSource(t *testing.T) {
	source, err := os.ReadFile("../openapi.json")
	if os.IsNotExist(err) {
		t.Skip("../openapi.json is not available")
	}
	if err != nil {
		t.Fatal(err)
	}
	local, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	if err := json.Unmarshal(source, &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(local, &b); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("openapi.json differs from ../openapi.json")
	}
}

// operations maps every operationId to a call of the method implementing it.
var operations = map[string]func(context.Context, *Client){
	"convert":        func(ctx context.Context, c *Client) { c.Convert(ctx, ConvertParams{URL: postURL}) },
	"convertByQuery": func(ctx context.Context, c *Client) { c.ConvertByQuery(ctx, ConvertParams{URL: postURL}) },
	"listReplies":    func(ctx context.Context, c *Client) { c.Replies(ctx, RepliesParams{URL: postURL, Max: 1}) },
	"getCredits":     func(ctx context.Context, c *Client) { c.Credits(ctx) },
	"swapProfile":    func(ctx context.Context, c *Client) { c.SwapProfile(ctx, "NASA", SwapParams{}) },
	"swapPost":       func(ctx context.Context, c *Client) { c.SwapPost(ctx, "NASA", "100", SwapParams{}) },
}

func TestEveryOperationHasAMethod(t *testing.T) {
	seen := map[string]bool{}
	for path, item := range loadSpec(t).Paths {
		for method, op := range item {
			if slices.Contains(op.Tags, "CLI login") {
				continue
			}
			seen[op.ID] = true
			call, ok := operations[op.ID]
			if !ok {
				t.Errorf("no method for operation %s", op.ID)
				continue
			}
			client, requests, _ := serve(t, failure(401, `{}`))
			call(context.Background(), client)
			want := strings.NewReplacer("{handle}", "NASA", "{id}", "100").Replace(path)
			if len(*requests) != 1 || (*requests)[0].method != strings.ToUpper(method) || (*requests)[0].path != want {
				t.Errorf("%s: requests = %+v, want %s %s", op.ID, *requests, method, want)
			}
		}
	}
	if len(seen) != len(operations) {
		t.Errorf("specification has %d operations, the SDK %d", len(seen), len(operations))
	}
}

func jsonFields(t reflect.Type) map[string]bool {
	fields := map[string]bool{}
	for _, f := range reflect.VisibleFields(t) {
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
			fields[name] = true
		}
	}
	return fields
}

func TestEveryParameterIsSupported(t *testing.T) {
	s := loadSpec(t)
	supported := jsonFields(reflect.TypeOf(ConvertParams{}))
	for name := range s.Components.Schemas["ConvertRequest"].Properties {
		if !supported[name] {
			t.Errorf("ConvertParams lacks %q", name)
		}
	}
	// Names that are not ConvertParams fields: path values and "thread=off", which
	// duplicates scope=post.
	other := []string{"handle", "id", "thread"}
	for _, item := range s.Paths {
		for _, op := range item {
			for _, p := range op.Parameters {
				if !supported[p.Name] && !slices.Contains(other, p.Name) {
					t.Errorf("%s: parameter %q is not supported", op.ID, p.Name)
				}
			}
		}
	}
}

func TestModelsHaveEveryField(t *testing.T) {
	s := loadSpec(t)
	for name, model := range map[string]any{
		"UserLite": UserLite{}, "User": User{}, "VideoVariant": VideoVariant{}, "Media": Media{},
		"Article": Article{}, "Poll": Poll{}, "Card": Card{}, "Tweet": Tweet{}, "Billing": Credits{},
		"ConvertResult": ConvertResult{},
		"RepliesResult": RepliesResult{}, "CreditBalance": CreditBalance{},
	} {
		properties := s.Components.Schemas[name].Properties
		if len(properties) == 0 {
			t.Errorf("schema %s not found", name)
		}
		fields := jsonFields(reflect.TypeOf(model))
		for property := range properties {
			if !fields[property] {
				t.Errorf("%s lacks %q", name, property)
			}
		}
	}
}

func TestErrorCodesMatch(t *testing.T) {
	packages, err := parser.ParseDir(token.NewFileSet(), ".", func(f fs.FileInfo) bool { return f.Name() == "errors.go" }, 0)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, pkg := range packages {
		ast.Inspect(pkg, func(n ast.Node) bool {
			v, ok := n.(*ast.ValueSpec)
			if ok && v.Type != nil {
				if ident, ok := v.Type.(*ast.Ident); ok && ident.Name == "ErrorCode" {
					value, err := strconv.Unquote(v.Values[0].(*ast.BasicLit).Value)
					if err != nil {
						t.Fatal(err)
					}
					codes = append(codes, value)
				}
			}
			return true
		})
	}
	want := slices.Clone(loadSpec(t).Components.Schemas["ErrorCode"].Enum)
	slices.Sort(codes)
	slices.Sort(want)
	if !slices.Equal(codes, want) {
		t.Errorf("codes = %v, want %v", codes, want)
	}
}
