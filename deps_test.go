package main

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "ofam.dev/o-csv"

func TestDependencyBoundaries(t *testing.T) {
	for _, source := range productionSources(t) {
		rel := filepath.ToSlash(source.path)
		peer := subsystemPeer(rel)
		for _, imported := range source.file.Imports {
			path, err := strconv.Unquote(imported.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if imported.Name != nil && imported.Name.Name == "." {
				t.Errorf("%s: dot import %s", rel, path)
			}
			target := strings.TrimPrefix(path, modulePath+"/")
			if peer != "" && strings.HasPrefix(target, "subsystems/") {
				other := subsystemPeer(target + "/entry.go")
				if other != peer && other != "values" {
					t.Errorf("%s: peer implementation import %s; use values ports", rel, path)
				}
			}
			if peer != "" && (target == "app" || target == "views" || target == "mcpui" || path == modulePath) {
				t.Errorf("%s: legacy import %s", rel, path)
			}
		}
	}
}

func TestValuesPure(t *testing.T) {
	for _, source := range productionSources(t) {
		if subsystemPeer(source.path) != "values" {
			continue
		}
		for _, imported := range source.file.Imports {
			path, _ := strconv.Unquote(imported.Path.Value)
			first := strings.Split(path, "/")[0]
			if strings.Contains(first, ".") || path == "C" {
				t.Errorf("%s: non-stdlib dependency %s", source.path, path)
			}
			switch path {
			case "os", "os/exec", "net", "net/http", "syscall", "unsafe":
				t.Errorf("%s: side-effect dependency %s", source.path, path)
			}
		}
	}
}

func TestExtBoundary(t *testing.T) {
	owners := map[string]map[string]bool{}
	for _, source := range productionSources(t) {
		for _, imported := range source.file.Imports {
			path, _ := strconv.Unquote(imported.Path.Value)
			if !strings.HasPrefix(path, modulePath+"/ext/") {
				continue
			}
			peer := subsystemPeer(source.path)
			if peer == "" || peer == "values" {
				t.Errorf("%s: adapter imported outside owning subsystem: %s", source.path, path)
				continue
			}
			base := filepath.Base(source.path)
			if base != "engine.go" && base != "adapter.go" && !strings.HasSuffix(base, "_adapter.go") {
				t.Errorf("%s: adapter must be in private engine/adapter layer", source.path)
			}
			if owners[path] == nil {
				owners[path] = map[string]bool{}
			}
			owners[path][peer] = true
		}
	}
	for path, peers := range owners {
		if len(peers) > 1 {
			t.Errorf("%s has %d subsystem owners", path, len(peers))
		}
	}
}

func TestSubsystemsCleanRoom(t *testing.T) {
	forbidden := map[string]bool{"App": true, "Doc": true, "Grid": true}
	for _, source := range productionSources(t) {
		if subsystemPeer(source.path) == "" {
			continue
		}
		ast.Inspect(source.file, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if forbidden[selector.Sel.Name] {
				t.Errorf("%s: legacy aggregate selector %s", source.path, selector.Sel.Name)
			}
			return true
		})
	}
}

func subsystemPeer(path string) string {
	parts := strings.Split(filepath.ToSlash(path), "/")
	if len(parts) >= 3 && parts[0] == "subsystems" {
		return parts[1]
	}
	return ""
}

func exported(name string) bool { return token.IsExported(name) }
