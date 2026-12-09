package invites_test

// The architecture rule, enforced by a test: the core must stay pure.
//
// The core may only import a small allow-list, and may not call the functions
// that read the clock or wait. If someone adds os.Getenv, math/rand, an HTTP
// client or time.Now() to the core, this test fails in CI.
//
// It is a guard, not a proof: it cannot detect every hidden dependency (a
// global variable, say). Code review still matters. But it turns the most
// common leaks into a red build.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Standard-library packages the core may import: pure computation only.
var allowedStdlib = map[string]bool{
	"errors":  true,
	"strings": true,
	"time":    true, // for the time.Time and time.Duration TYPES, not for the clock
}

// Sibling packages of this repository the core may import: both are pure.
var allowedSiblingSuffixes = []string{"/01-result", "/05-generic-map-filter"}

// Functions of the time package that read the clock or wait.
var forbiddenTimeCalls = map[string]bool{
	"Now": true, "Since": true, "Until": true, "Sleep": true,
	"After": true, "AfterFunc": true, "Tick": true,
	"NewTimer": true, "NewTicker": true,
}

func isAllowedImport(path string) bool {
	if allowedStdlib[path] {
		return true
	}
	for _, suffix := range allowedSiblingSuffixes {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

// violations reports every way src breaks the purity rule.
func violations(filename, src string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	var out []string

	timeName := "time" // the local name of the time package, if imported
	for _, imp := range file.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if !isAllowedImport(path) {
			out = append(out, filename+": forbidden import "+strconv.Quote(path))
		}
		if path == "time" && imp.Name != nil {
			timeName = imp.Name.Name
		}
	}

	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == timeName && forbiddenTimeCalls[sel.Sel.Name] {
			pos := fset.Position(sel.Pos())
			out = append(out, pos.String()+": forbidden call time."+sel.Sel.Name)
		}
		return true
	})

	sort.Strings(out)
	return out, nil
}

func TestCoreIsPure(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("core", "*.go"))
	if err != nil {
		t.Fatal(err)
	}

	checked := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue // tests may use anything; the rule is about production code
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := violations(name, string(src))
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range got {
			t.Error(v)
		}
		checked++
	}

	if checked == 0 {
		t.Fatal("no core source file found: the guard checked nothing")
	}
}

// The guard itself is tested: it must catch what it claims to catch.
func TestTheGuardCatchesLeaks(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string // substrings expected in the violations
	}{
		{
			"clean core",
			"package core\nimport \"time\"\nfunc f(now time.Time) time.Time { return now.Add(time.Hour) }\n",
			nil,
		},
		{
			"reads the clock",
			"package core\nimport \"time\"\nfunc f() time.Time { return time.Now() }\n",
			[]string{"forbidden call time.Now"},
		},
		{
			"waits",
			"package core\nimport \"time\"\nfunc f() { time.Sleep(time.Second) }\n",
			[]string{"forbidden call time.Sleep"},
		},
		{
			"imports os",
			"package core\nimport \"os\"\nvar _ = os.Args\n",
			[]string{`forbidden import "os"`},
		},
		{
			"imports math/rand and net/http",
			"package core\nimport (\n\t\"math/rand\"\n\t\"net/http\"\n)\nvar _ = rand.Int\nvar _ = http.StatusOK\n",
			[]string{`forbidden import "math/rand"`, `forbidden import "net/http"`},
		},
		{
			"aliased time package",
			"package core\nimport t \"time\"\nfunc f() t.Time { return t.Now() }\n",
			[]string{"forbidden call time.Now"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := violations("snippet.go", tt.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(tt.want) == 0 && len(got) != 0 {
				t.Fatalf("clean code was flagged: %v", got)
			}
			for _, want := range tt.want {
				found := false
				for _, v := range got {
					if strings.Contains(v, want) {
						found = true
					}
				}
				if !found {
					t.Fatalf("violations %v do not contain %q", got, want)
				}
			}
		})
	}
}
