package main

import (
	"encoding/json"
	"go/ast"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func forbiddenProperty(name string) bool {
	lower := strings.ToLower(name)
	for _, part := range []string{"formhidden", "omitfrom", "hidein", "skipin", "internalonly", "readonly"} {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return lower == "hidden"
}
func catalogViolations(value any, path string) []string {
	var out []string
	switch node := value.(type) {
	case map[string]any:
		for key, item := range node {
			if forbiddenProperty(key) {
				out = append(out, path+": forbidden property "+key)
			}
			out = append(out, catalogViolations(item, path+"."+key)...)
		}
		if node["kind"] == "mode" {
			if props, ok := node["properties"].(map[string]any); ok && props["base"] == "normal" && node["id"] != "normal" {
				out = append(out, path+": modal mode inherits normal")
			}
		}
		if node["kind"] == "binding" {
			if props, ok := node["properties"].(map[string]any); ok {
				if keys, ok := props["keys"].([]any); ok {
					for _, key := range keys {
						if key == "[" || key == "]" {
							if props["command"] != "page.prev" && props["command"] != "page.next" {
								out = append(out, path+": reserved page bracket")
							}
						}
					}
				}
			}
		}
	case []any:
		for _, item := range node {
			out = append(out, catalogViolations(item, path)...)
		}
	case string:
		for _, guard := range []string{"!facts.column", "!facts.readOnly"} {
			if strings.Contains(strings.ReplaceAll(node, " ", ""), guard) {
				out = append(out, path+": property category exclusion")
			}
		}
	}
	return out
}
func TestCatalogUniversalPipeline(t *testing.T) {
	paths, err := filepath.Glob("ext/config/catalog/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("missing universal catalog")
	}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatal(err)
		}
		for _, violation := range catalogViolations(value, path) {
			t.Error(violation)
		}
	}
}
func TestNoHiding(t *testing.T) {
	for _, s := range productionSources(t) {
		ast.Inspect(s.file, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && forbiddenProperty(id.Name) {
				t.Errorf("%s: forbidden property identifier %s", s.path, id.Name)
			}
			return true
		})
	}
}
func TestNoColourLiterals(t *testing.T) {
	color := regexp.MustCompile(`^#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?([0-9a-fA-F]{2})?$`)
	for _, s := range productionSources(t) {
		ast.Inspect(s.file, func(n ast.Node) bool {
			if lit, ok := n.(*ast.BasicLit); ok {
				if value, err := strconv.Unquote(lit.Value); err == nil && color.MatchString(value) {
					t.Errorf("%s: color literal belongs in theme data", s.path)
				}
			}
			return true
		})
	}
}
func TestNoCustomModals(t *testing.T) {
	for _, s := range productionSources(t) {
		if strings.HasSuffix(s.path, "_modal.go") {
			t.Errorf("%s: feature modal wrapper", s.path)
		}
		for _, i := range s.file.Imports {
			path, _ := strconv.Unquote(i.Path.Value)
			if strings.HasSuffix(path, "/modal") {
				t.Errorf("%s: custom modal adapter", s.path)
			}
		}
	}
}
func TestCatalogGuardNegativeFixtures(t *testing.T) {
	var fixture any
	err := json.Unmarshal([]byte(`[{"kind":"mode","id":"overlay","properties":{"base":"normal"}},{"kind":"binding","properties":{"keys":["["],"command":"move.left","when":"!facts.column"}},{"renamed":{"SkipInShow":true}}]`), &fixture)
	if err != nil {
		t.Fatal(err)
	}
	if got := catalogViolations(fixture, "fixture"); len(got) != 4 {
		t.Fatalf("expected four semantic violations, got %v", got)
	}
}
