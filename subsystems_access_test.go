package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
)

var typedOnce sync.Once
var typedPackages []*packages.Package
var typedError error

func typedSources(t *testing.T) []*packages.Package {
	t.Helper()
	typedOnce.Do(func() {
		typedPackages, typedError = packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo}, "./...")
	})
	if typedError != nil {
		t.Fatal(typedError)
	}
	for _, pkg := range typedPackages {
		for _, err := range pkg.Errors {
			t.Error(err)
		}
	}
	return typedPackages
}
func namedType(typ types.Type) *types.Named {
	for {
		switch value := types.Unalias(typ).(type) {
		case *types.Pointer:
			typ = value.Elem()
		case *types.Named:
			return value.Origin()
		default:
			return nil
		}
	}
}
func functionOwner(info *types.Info, decl *ast.FuncDecl) *types.Named {
	if decl.Recv != nil {
		return namedType(info.TypeOf(decl.Recv.List[0].Type))
	}
	if !strings.HasPrefix(decl.Name.Name, "New") && !strings.HasPrefix(decl.Name.Name, "new") {
		return nil
	}
	if decl.Type.Results == nil || len(decl.Type.Results.List) == 0 {
		return nil
	}
	return namedType(info.TypeOf(decl.Type.Results.List[0].Type))
}
func fieldOwner(selection *types.Selection) *types.Named {
	current := selection.Recv()
	for i, index := range selection.Index() {
		named := namedType(current)
		if named == nil {
			return nil
		}
		structure, ok := named.Underlying().(*types.Struct)
		if !ok {
			return nil
		}
		if i == len(selection.Index())-1 {
			return named
		}
		current = structure.Field(index).Type()
	}
	return nil
}
func ownedType(typ *types.Named) bool {
	return typ != nil && typ.Obj().Pkg() != nil && strings.HasPrefix(typ.Obj().Pkg().Path(), modulePath+"/subsystems/")
}
func accessViolations(file *ast.File, info *types.Info, set *token.FileSet) []string {
	var violations []string
	for _, decl := range file.Decls {
		function, ok := decl.(*ast.FuncDecl)
		if !ok || function.Body == nil {
			continue
		}
		owner := functionOwner(info, function)
		ast.Inspect(function.Body, func(node ast.Node) bool {
			selector, ok := node.(*ast.SelectorExpr)
			if ok {
				selection := info.Selections[selector]
				if selection != nil && selection.Kind() == types.FieldVal {
					target := fieldOwner(selection)
					if ownedType(target) && target != owner {
						violations = append(violations, set.Position(selector.Pos()).String()+": cross-type field access "+selector.Sel.Name)
					}
				}
			}
			literal, ok := node.(*ast.CompositeLit)
			if ok {
				target := namedType(info.TypeOf(literal))
				if ownedType(target) && target != owner && len(literal.Elts) > 0 {
					violations = append(violations, set.Position(literal.Pos()).String()+": foreign composite literal "+target.Obj().Name())
				}
			}
			return true
		})
	}
	return violations
}
func TestNoCrossTypeFieldAccess(t *testing.T) {
	for _, pkg := range typedSources(t) {
		for _, file := range pkg.Syntax {
			path := pkg.Fset.Position(file.Pos()).Filename
			if strings.HasSuffix(path, "_test.go") || strings.Contains(filepath.ToSlash(path), "/ext/") {
				continue
			}
			for _, violation := range accessViolations(file, pkg.TypesInfo, pkg.Fset) {
				t.Error(violation)
			}
		}
	}
}
func TestCrossTypeGuardSemanticFixtures(t *testing.T) {
	source := `package fixture
 type Storage[T any] struct{ secret T }
 type Alias = Storage[int]
 type Wrapper struct{ *Storage[int] }
 type Other struct{}
 func NewStorage[T any](v T)*Storage[T]{return &Storage[T]{secret:v}}
 func(s *Storage[T])Value()T{return s.secret}
 func(o *Other)Break(s *Alias,w *Wrapper){_ = s.secret; s.secret=4; _ = &s.secret; _=w.secret; _=func()int{return s.secret}; _=&Storage[int]{secret:2}}
 func Read(s *Alias)int{return s.Value()}
 `
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "fixture.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	if _, err := new(types.Config).Check(modulePath+"/subsystems/fixture", set, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	violations := accessViolations(file, info, set)
	if len(violations) != 6 {
		t.Fatalf("semantic fixture violations = %v; want six", violations)
	}
}
