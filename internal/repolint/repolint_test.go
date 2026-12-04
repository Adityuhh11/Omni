package repolint

import (
	"bufio"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

const root = "../.."

// skipDirs are folders with no source of ours, or source that is generated.
var skipDirs = map[string]bool{".git": true, "node_modules": true, "bindings": true, "dist": true, "bin": true, ".venv": true, ".claude": true}

func walk(t *testing.T, fn func(rel string, d fs.DirEntry)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, path)
		fn(filepath.ToSlash(rel), d)
		return nil
	})
	if err != nil {
		t.Fatalf("walk the repository: %v", err)
	}
}

func goFiles(t *testing.T) []string {
	var files []string
	walk(t, func(rel string, d fs.DirEntry) {
		if !d.IsDir() && strings.HasSuffix(rel, ".go") {
			files = append(files, rel)
		}
	})
	return files
}

var systemSuffix = regexp.MustCompile(`_(windows|darwin)(_test)?\.go$`)

func parse(t *testing.T, rel string, mode parser.Mode) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, rel), nil, mode)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return f
}

func read(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(b)
}

func TestEveryPackageHasADocComment(t *testing.T) {
	documented := map[string]bool{}
	for _, rel := range goFiles(t) {
		dir := filepath.Dir(rel)
		if _, seen := documented[dir]; !seen {
			documented[dir] = false
		}
		if !strings.HasSuffix(rel, "_test.go") && parse(t, rel, parser.PackageClauseOnly|parser.ParseComments).Doc != nil {
			documented[dir] = true
		}
	}
	for dir, ok := range documented {
		if !ok {
			t.Errorf("%s: no package doc comment (// Package x ...)", dir)
		}
	}
}

// Shared files hold logic only; what calls the system lives in x_windows.go or x_darwin.go (docs/ARCHITECTURE.md, Platform code).
func TestSharedFilesCallNoSystem(t *testing.T) {
	banned := map[string]bool{"C": true, "golang.org/x/sys/windows": true, "golang.org/x/sys/unix": true}
	for _, rel := range goFiles(t) {
		if strings.Contains(rel, "_other") && strings.HasSuffix(rel, ".go") {
			t.Errorf("%s: two systems are supported; a stub for a third only pretends", rel)
		}
		if systemSuffix.MatchString(rel) {
			continue
		}
		src := read(t, rel)
		if regexp.MustCompile(`(?m)^//go:build`).MatchString(src) {
			t.Errorf("%s: a build constraint in a shared file; name it x_windows.go or x_darwin.go instead", rel)
		}
		for _, imp := range parse(t, rel, parser.ImportsOnly).Imports {
			if path, _ := strconv.Unquote(imp.Path.Value); banned[path] {
				t.Errorf("%s imports %q: system code goes in a _windows.go or _darwin.go file", rel, path)
			}
		}
	}
}

func TestArchitectureNamesEveryPackage(t *testing.T) {
	doc := read(t, "docs/ARCHITECTURE.md")
	_, platform, found := strings.Cut(doc, "## Platform code")
	if !found {
		t.Fatal("docs/ARCHITECTURE.md has no Platform code section")
	}
	named := func(text, pkg string) bool { return strings.Contains(text, "`"+pkg+"`") }
	entries, err := os.ReadDir(filepath.Join(root, "internal"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() && !named(doc, e.Name()) {
			t.Errorf("internal/%s is not in docs/ARCHITECTURE.md's package table", e.Name())
		}
	}
	systemDirs := map[string]bool{}
	for _, rel := range goFiles(t) {
		if systemSuffix.MatchString(rel) && !strings.HasSuffix(rel, "_test.go") {
			systemDirs[filepath.ToSlash(filepath.Dir(rel))] = true
		}
	}
	for dir := range systemDirs {
		if !named(platform, filepath.Base(dir)) && !named(platform, dir) {
			t.Errorf("%s has system files but no row in docs/ARCHITECTURE.md's platform table", dir)
		}
	}
}

// ponytail: matches an argument named err, not any value of type error; type-check with go/types if that misses real cases.
func TestErrorsAreWrapped(t *testing.T) {
	for _, rel := range goFiles(t) {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, filepath.Join(root, rel), nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		allowed := map[int]bool{} // a line with a "%v:" comment says why the error is not wrapped (it may be nil)
		for _, c := range f.Comments {
			if strings.Contains(c.Text(), "%v:") {
				allowed[fset.Position(c.Pos()).Line] = true
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) < 2 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Errorf" || !isIdent(sel.X, "fmt") {
				return true
			}
			format, ok := call.Args[0].(*ast.BasicLit)
			if !ok || strings.Contains(format.Value, "%w") {
				return true
			}
			for _, a := range call.Args[1:] {
				if isIdent(a, "err") && !allowed[fset.Position(call.Pos()).Line] {
					t.Errorf("%s: fmt.Errorf formats err without %%w, which drops errors.Is and errors.As", fset.Position(call.Pos()))
				}
			}
			return true
		})
	}
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// A dependency that ships with Omni or that its setup installs is named in THIRD_PARTY_NOTICES.md.
func TestDependenciesHaveNotices(t *testing.T) {
	notices := strings.ToLower(read(t, "THIRD_PARTY_NOTICES.md"))
	var deps []string

	inRequire := false
	sc := bufio.NewScanner(strings.NewReader(read(t, "go.mod")))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case line == "require (":
			inRequire = true
		case line == ")":
			inRequire = false
		case inRequire && !strings.Contains(line, "// indirect"):
			deps = append(deps, strings.Fields(line)[0])
		}
	}

	var pkg struct{ Dependencies map[string]string }
	if err := json.Unmarshal([]byte(read(t, "frontend/package.json")), &pkg); err != nil {
		t.Fatal(err)
	}
	for name := range pkg.Dependencies {
		deps = append(deps, name)
	}

	var py struct {
		Project struct {
			Dependencies         []string
			OptionalDependencies map[string][]string `toml:"optional-dependencies"`
		}
	}
	if err := toml.Unmarshal([]byte(read(t, "sidecar/pyproject.toml")), &py); err != nil {
		t.Fatal(err)
	}
	pyName := regexp.MustCompile(`^[A-Za-z0-9_.\-]+`)
	reqs := py.Project.Dependencies
	for _, group := range py.Project.OptionalDependencies {
		reqs = append(reqs, group...)
	}
	for _, r := range reqs {
		deps = append(deps, pyName.FindString(r))
	}

	for _, d := range deps {
		if !strings.Contains(notices, "| "+strings.ToLower(d)+" |") {
			t.Errorf("dependency %s is not in THIRD_PARTY_NOTICES.md", d)
		}
	}
}

// Files already longer than the limit when it was set; split one and take it off the list.
var longFiles = map[string]bool{
	"cmd/omni/main.go": true, "frontend/src/App.svelte": true, "frontend/src/Calendar.svelte": true, "frontend/src/Chat.svelte": true,
	"frontend/src/IndexMap.svelte": true, "internal/config/config.go": true, "internal/config/config_test.go": true,
	"internal/settingsui/service_test.go": true, "sidecar/src/omni_memory/indexer.py": true, "sidecar/tests/test_indexer.py": true,
}

func TestFilesStaySmall(t *testing.T) {
	const limit = 600
	walk(t, func(rel string, d fs.DirEntry) {
		ext := filepath.Ext(rel)
		if d.IsDir() || longFiles[rel] || (ext != ".go" && ext != ".py" && ext != ".ts" && ext != ".svelte") {
			return
		}
		if n := strings.Count(read(t, rel), "\n"); n > limit {
			t.Errorf("%s has %d lines (limit %d): split it by responsibility", rel, n, limit)
		}
	})
}

// Errors are never swallowed (AGENTS.md): in eval runs agents wrote `if err != nil { return }` in functions that return nothing, and
// ignored Windows calls with `_ =`. Ignoring one is allowed with a comment on the line that says why.
func TestErrorsAreNotSwallowed(t *testing.T) {
	for _, rel := range goFiles(t) {
		if strings.HasSuffix(rel, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, filepath.Join(root, rel), nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		commented := map[int]bool{}
		for _, c := range f.Comments {
			commented[fset.Position(c.Pos()).Line] = true
		}
		var check func(n ast.Node, returnsNothing bool) bool
		check = func(n ast.Node, returnsNothing bool) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil {
					ast.Inspect(n.Body, func(m ast.Node) bool { return check(m, n.Type.Results == nil) })
				}
				return false
			case *ast.FuncLit:
				ast.Inspect(n.Body, func(m ast.Node) bool { return check(m, n.Type.Results == nil) })
				return false
			case *ast.IfStmt:
				if returnsNothing && isErrNotNil(n.Cond) && len(n.Body.List) == 1 {
					if ret, ok := n.Body.List[0].(*ast.ReturnStmt); ok && len(ret.Results) == 0 && !commented[fset.Position(ret.Pos()).Line] {
						t.Errorf("%s: an error is dropped by a bare return; return it, log it, or say why on the line", fset.Position(n.Pos()))
					}
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == 1 && isIdent(n.Lhs[0], "_") && len(n.Rhs) == 1 {
					if call, ok := n.Rhs[0].(*ast.CallExpr); ok {
						if sel, ok := call.Fun.(*ast.SelectorExpr); ok && isIdent(sel.X, "windows") && sel.Sel.Name != "CloseHandle" && !commented[fset.Position(n.Pos()).Line] {
							t.Errorf("%s: the error of windows.%s is ignored without a comment saying why", fset.Position(n.Pos()), sel.Sel.Name)
						}
					}
				}
			}
			return true
		}
		ast.Inspect(f, func(n ast.Node) bool { return check(n, false) })
	}
}

func isErrNotNil(e ast.Expr) bool {
	b, ok := e.(*ast.BinaryExpr)
	return ok && b.Op == token.NEQ && isIdent(b.X, "err") && isIdent(b.Y, "nil")
}
