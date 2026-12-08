package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
)

type productionSource struct {
	path string
	file *ast.File
	set  *token.FileSet
	data []byte
}

var sourcesOnce sync.Once
var sourcesCache []productionSource
var sourcesError error

func productionSources(t *testing.T) []productionSource {
	t.Helper()
	sourcesOnce.Do(func() {
		sourcesError = filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if strings.HasPrefix(entry.Name(), ".") && path != "." || entry.Name() == "vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			set := token.NewFileSet()
			file, err := parser.ParseFile(set, path, data, 0)
			if err != nil {
				return err
			}
			sourcesCache = append(sourcesCache, productionSource{path, file, set, data})
			return nil
		})
	})
	if sourcesError != nil {
		t.Fatal(sourcesError)
	}
	return sourcesCache
}
func TestNoGodFiles(t *testing.T) {
	for _, s := range productionSources(t) {
		lines := strings.Count(string(s.data), "\n")
		if len(s.data) > 0 && s.data[len(s.data)-1] != '\n' {
			lines++
		}
		if lines >= 1000 {
			t.Errorf("%s: %d lines; must be <1000", s.path, lines)
		}
	}
}
func TestDomainFilenames(t *testing.T) {
	pattern := regexp.MustCompile(`^(wave|sprint|phase|milestone)`)
	for _, s := range productionSources(t) {
		if pattern.MatchString(filepath.Base(s.path)) {
			t.Errorf("%s: use responsibility filename", s.path)
		}
	}
}
func TestSubsystemLayout(t *testing.T) {
	peers := map[string]bool{}
	for _, s := range productionSources(t) {
		peer := subsystemPeer(s.path)
		if peer == "" {
			continue
		}
		peers[peer] = true
		if len(strings.Split(filepath.ToSlash(s.path), "/")) != 3 {
			t.Errorf("%s: nested subsystem", s.path)
		}
		ast.Inspect(s.file, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && strings.Contains(id.Name, "Facade") {
				t.Errorf("%s: forbidden Facade identifier %s", s.path, id.Name)
			}
			return true
		})
	}
	for _, peer := range []string{"automation", "catalog", "documents", "formats", "presentation", "queries", "tables", "workspace", "values"} {
		if !peers[peer] {
			t.Errorf("missing subsystem %s", peer)
		}
		if peer != "values" {
			if _, err := os.Stat(filepath.Join("subsystems", peer, peer+".go")); err != nil {
				t.Error(err)
			}
		}
	}
}
func TestStatefulAggregatesEncapsulated(t *testing.T) {
	for _, s := range productionSources(t) {
		if subsystemPeer(s.path) == "" {
			continue
		}
		ast.Inspect(s.file, func(n ast.Node) bool {
			typ, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := typ.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, field := range st.Fields.List {
				if len(field.Names) == 0 {
					t.Errorf("%s: %s embeds foreign state", s.path, typ.Name)
				}
				for _, name := range field.Names {
					if exported(name.Name) {
						t.Errorf("%s: %s exports field %s", s.path, typ.Name, name)
					}
				}
			}
			return true
		})
	}
}
func TestEnginesSealed(t *testing.T) {
	for _, s := range productionSources(t) {
		if subsystemPeer(s.path) == "" {
			continue
		}
		ast.Inspect(s.file, func(n ast.Node) bool {
			typ, ok := n.(*ast.TypeSpec)
			if ok && exported(typ.Name.Name) && strings.Contains(strings.ToLower(typ.Name.Name), "engine") {
				t.Errorf("%s: exported engine %s", s.path, typ.Name)
			}
			return true
		})
	}
}
func complexity(node ast.Node) int {
	count := 1
	ast.Inspect(node, func(n ast.Node) bool {
		if n != node {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
		}
		switch value := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			count++
		case *ast.CaseClause:
			if value.List != nil {
				count++
			}
		case *ast.CommClause:
			if value.Comm != nil {
				count++
			}
		case *ast.BinaryExpr:
			if value.Op == token.LAND || value.Op == token.LOR {
				count++
			}
		}
		return true
	})
	return count
}
func TestSubsystemsMaxComplexity(t *testing.T) {
	for _, s := range productionSources(t) {
		if subsystemPeer(s.path) == "" {
			continue
		}
		ast.Inspect(s.file, func(n ast.Node) bool {
			var body ast.Node
			var name string
			switch f := n.(type) {
			case *ast.FuncDecl:
				body = f.Body
				name = f.Name.Name
			case *ast.FuncLit:
				body = f.Body
				name = "closure"
			default:
				return true
			}
			if body != nil {
				if count := complexity(body); count > 12 {
					t.Errorf("%s: %s complexity %d >12", s.set.Position(n.Pos()), name, count)
				}
			}
			return true
		})
	}
}
func TestEntryPointPurity(t *testing.T) {
	for _, s := range productionSources(t) {
		peer := subsystemPeer(s.path)
		if peer == "" || peer == "values" || filepath.Base(s.path) != peer+".go" {
			continue
		}
		entries := map[string]int{}
		for _, decl := range s.file.Decls {
			if gen, ok := decl.(*ast.GenDecl); ok {
				for _, spec := range gen.Specs {
					if typ, ok := spec.(*ast.TypeSpec); ok && exported(typ.Name.Name) {
						if _, ok := typ.Type.(*ast.StructType); ok {
							entries[typ.Name.Name] = 0
						}
					}
				}
			}
		}
		if len(entries) != 1 {
			t.Errorf("%s: expected one sealed entry type, got %d", s.path, len(entries))
		}
		for _, decl := range s.file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || f.Recv == nil || f.Body == nil {
				continue
			}
			name := receiverName(f.Recv.List[0].Type)
			if _, ok := entries[name]; !ok {
				continue
			}
			entries[name]++
			if len(f.Body.List) > 3 || s.set.Position(f.Body.Rbrace).Line-s.set.Position(f.Body.Lbrace).Line > 4 {
				t.Errorf("%s: entry %s is not a thin delegate", s.path, f.Name)
			}
			ast.Inspect(f.Body, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt:
					t.Errorf("%s: entry %s contains policy", s.path, f.Name)
				}
				return true
			})
		}
		for name, count := range entries {
			if count < 1 || count > 3 {
				t.Errorf("%s: entry %s has %d lifecycle methods", s.path, name, count)
			}
		}
	}
}
func receiverName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return receiverName(e.X)
	case *ast.IndexExpr:
		return receiverName(e.X)
	case *ast.IndexListExpr:
		return receiverName(e.X)
	}
	return ""
}
