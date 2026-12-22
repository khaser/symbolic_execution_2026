// Package ssa предоставляет функции для построения SSA представления
package ssa

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// Builder отвечает за построение SSA из исходного кода Go
type Builder struct {
	fset *token.FileSet
}

// NewBuilder создаёт новый экземпляр Builder
func NewBuilder() *Builder {
	return &Builder{
		fset: token.NewFileSet(),
	}
}

// ParseAndBuildSSA парсит исходный код Go и создаёт SSA представление
// Возвращает SSA программу и функцию по имени
func (b *Builder) ParseAndBuildSSA(source string, funcName string) (*ssa.Function, error) {
	if b.fset == nil {
		b.fset = token.NewFileSet()
	}

	// 1. Парсинг исходного кода с помощью go/parser
	file, err := parser.ParseFile(b.fset, "input.go", source, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Go source: %w", err)
	}

	pkgName := file.Name.Name
	pkg := types.NewPackage("input", pkgName)
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Scopes:     make(map[ast.Node]*types.Scope),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Instances:  make(map[*ast.Ident]types.Instance),
	}
	cfg := &types.Config{
		Importer: importer.Default(),
	}
	if err := types.NewChecker(cfg, b.fset, pkg, info).Files([]*ast.File{file}); err != nil {
		return nil, fmt.Errorf("failed to type-check package: %w", err)
	}

	// 2. Создание SSA программы
	prog := ssa.NewProgram(b.fset, ssa.BuilderMode(0))

	created := make(map[*types.Package]bool)
	var createImports func([]*types.Package)
	createImports = func(pkgs []*types.Package) {
		for _, p := range pkgs {
			if created[p] {
				continue
			}
			created[p] = true
			prog.CreatePackage(p, nil, nil, true)
			createImports(p.Imports())
		}
	}
	createImports(pkg.Imports())

	ssaPkg := prog.CreatePackage(pkg, []*ast.File{file}, info, false)
	ssaPkg.Build()

	// 3. Поиск нужной функции по имени
	fn := ssaPkg.Func(funcName)
	if fn == nil {
		return nil, fmt.Errorf("function %q not found in package %q", funcName, pkgName)
	}

	return fn, nil
}
