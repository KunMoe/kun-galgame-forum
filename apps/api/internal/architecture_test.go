// Package internal_test guards how the packages may depend on each other.
//
//	cmd, internal/app        assemble everything
//	internal/platform/M      one module per part of the forum
//	internal/infrastructure  what every module stands on; knows no module
//	pkg                      clients and helpers; knows nothing of this service
//
// A module shows the others its domain types (model), its wire types (the
// packages ending in repr) and any other package it names; its repository, sqlcgen,
// service, handler and apiv1 packages are its own. What a module needs another
// one to do it asks for in an interface, which internal/app satisfies.
package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const module = "kun-galgame-api/"

type source struct {
	pkg     string
	file    string
	imports []string
	isTest  bool
}

func sources(t *testing.T) []source {
	t.Helper()
	var out []source
	err := filepath.WalkDir("..", func(file string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(file, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		rel := filepath.ToSlash(strings.TrimPrefix(file, "../"))
		s := source{pkg: path.Dir(rel), file: rel, isTest: strings.HasSuffix(rel, "_test.go")}
		for _, im := range f.Imports {
			p, err := strconv.Unquote(im.Path.Value)
			if err != nil {
				return err
			}
			s.imports = append(s.imports, strings.TrimPrefix(p, module))
		}
		out = append(out, s)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 500 {
		t.Fatalf("only %d files read: the walk no longer starts at the module root", len(out))
	}
	return out
}

func under(pkg string, dirs ...string) bool {
	return slices.ContainsFunc(dirs, func(d string) bool { return pkg == d || strings.HasPrefix(pkg, d+"/") })
}

func moduleOf(pkg string) string {
	rest, ok := strings.CutPrefix(pkg, "internal/platform/")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

var private = regexp.MustCompile(`/(repository|sqlcgen|service|handler|apiv1)(/|$)`)

func TestLayersPointInward(t *testing.T) {
	for _, s := range sources(t) {
		if s.isTest {
			continue
		}
		for _, im := range s.imports {
			switch {
			case under(s.pkg, "pkg") && under(im, "internal", "cmd"),
				under(s.pkg, "internal/infrastructure") && under(im, "internal/platform", "internal/app"),
				under(s.pkg, "internal/platform") && under(im, "internal/app"):
				t.Errorf("%s imports %s, which is a layer above it", s.file, im)
			}
		}
	}
}

func TestModulesKeepTheirInternals(t *testing.T) {
	for _, s := range sources(t) {
		from := moduleOf(s.pkg)
		if s.isTest || from == "" {
			continue
		}
		for _, im := range s.imports {
			if to := moduleOf(im); to != "" && to != from && private.MatchString(im) {
				t.Errorf("%s reaches into %s: ask for what it needs in an interface, or have %s publish it", s.file, im, to)
			}
		}
	}
}

// The rest either has its SQL checked by sqlc, beside its queries.sql, or is
// listed here with the reason it cannot be.
var writesSQL = map[string]string{
	"internal/platform/galgame/relocation": "an operator's tool over tables of several slices",
	"internal/platform/image/refping":      "finds the columns that hold image hashes in the live schema",
}

func TestSQLStaysInRepositories(t *testing.T) {
	runs := regexp.MustCompile(`\bdatabase\.(Rows|Value|Column|Exec)\b|\.(QueryRow|SendBatch|CopyFrom)\(`)
	for _, s := range sources(t) {
		if s.isTest || moduleOf(s.pkg) == "" || strings.HasSuffix(s.pkg, "repository") || strings.HasSuffix(s.pkg, "sqlcgen") {
			continue
		}
		if _, ok := writesSQL[s.pkg]; ok {
			continue
		}
		if at := runs.FindString(read(t, s.file)); at != "" {
			t.Errorf("%s runs SQL itself (%s): move it to the module's repository", s.file, at)
		}
	}
}

func TestRetiredDependenciesStayOut(t *testing.T) {
	for _, s := range sources(t) {
		for _, im := range s.imports {
			if under(im, "gorm.io", "github.com/gofiber", "github.com/valyala/fasthttp") {
				t.Errorf("%s imports %s: the server is net/http and the SQL is sqlc's", s.file, im)
			}
		}
	}
}

func read(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", file))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
