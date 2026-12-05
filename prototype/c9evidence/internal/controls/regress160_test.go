package controls

// Review 160 regressions (tool record §15.3): B-159-1-R through the actual
// B5 (R-A′), and the strict comparator of N-160-1. The expectations were
// written before the fix (§15.3); only existing APIs are used, so the cases
// also run on the implementation before the fix.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const (
	r160XSys    = "golang.org/x/sys/c9"
	r160XMod    = "golang.org/x/sys"
	r160XVer    = "v0.1.0"
	r160Outside = "example.com/outside"
	// The fixture module's h1 and go.mod h1, computed outside the tool with
	// dirhash's Hash1 algorithm (checked first on Q's two hashes).
	r160XH1      = "h1:R/kh1z2ikygiuM1IWurvMuFUJiQznJKejLnmpN7zJRg="
	r160XGoModH1 = "h1:eDnMOwurel3oig4cVhEyo0CBjruPCG0pySG6biBkI5c="
)

// r160XFiles are the golang.org/x/sys v0.1.0 fixture module's files: c9.go
// imports nothing; c_cgo.go is compiled in production-cgo1 only and
// imports "C" and golang.org/x/c9fix/w.
var r160XFiles = map[string]string{
	"go.mod":      "module golang.org/x/sys\n\ngo 1.22\n",
	"c9/c9.go":    "package c9\n\n// Z is used by the main package.\nconst Z = 1\n",
	"c9/c_cgo.go": "//go:build cgo\n\npackage c9\n\nimport (\n\t\"C\"\n\n\t_ \"golang.org/x/c9fix/w\"\n)\n",
}

// R-A′ (Review 160 §3): an x/sys importer's production-cgo1 file imports a
// source path its own ImportMap maps to a target that is not the vendor
// path, not in its Imports and not in the package table. The edge has all
// four failures of items 1 to 4 and none of items 5 and 6; B5 refuses, and
// S and K are not evaluated. c9fix/s's vendored edges stay healthy.
func TestR160XSysCombined(t *testing.T) {
	e, _ := newEnv(t)
	files := r159Base()
	files["rf/main.go"] = "package main\n\nimport (\n\t\"c9fix/s\"\n\t\"example.com/q\"\n\t\"golang.org/x/sys/c9\"\n)\n\nfunc main() { _, _, _ = q.V, s.W, c9.Z }\n"
	files["rf/go.mod"] = "module example.com/rf\n\ngo 1.22\n\nrequire (\n\texample.com/q v1.0.0\n\tgolang.org/x/sys v0.1.0\n)\n"
	files["rf/go.sum"] = rfFiles()["go.sum"] +
		r160XMod + " " + r160XVer + " " + r160XH1 + "\n" + r160XMod + " " + r160XVer + "/go.mod " + r160XGoModH1 + "\n"
	for k, v := range r160XFiles {
		files["modcache/golang.org/x/sys@v0.1.0/"+k] = v
	}
	list := func(s *rfSetup) []r159Pkg {
		dir := filepath.Join(s.root, "modcache", "golang.org", "x", "sys@v0.1.0")
		mod := fmt.Sprintf(`{"Path":%q,"Version":%q,"Dir":%q,"GoVersion":"1.22","Sum":%q,"GoModSum":%q}`, r160XMod, r160XVer, dir, r160XH1, r160XGoModH1)
		x := r159Pkg{ImportPath: r160XSys, Dir: filepath.Join(dir, "c9"), Name: "c9", Module: json.RawMessage(mod), GoFiles: []string{"c9.go"},
			ImportMap: map[string]string{r159RawW: r160Outside}}
		return []r159Pkg{s.r159V(), s.r159Q(), x,
			s.r159S([]string{"a.go", "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor}),
			s.r159Main(r159S, r160XSys)}
	}
	res, norm, _ := r159Run(t, e, "R160", r159Case{files: files, list: list}, r159Config(t, e, 0))
	d := r159RawW + " -> " + r160Outside
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(
		r159J3(r160XSys, "c_cgo.go", "production-cgo1", "mapped import of a non-standard importer", d),
		r159J3(r160XSys, "c_cgo.go", "production-cgo1", "mapped import is not the standard library vendor path", d),
		r159J3(r160XSys, "c_cgo.go", "production-cgo1", "mapped import not in the importer's Imports", d),
		r159J3(r160XSys, "c_cgo.go", "production-cgo1", "mapped import target not listed", d)))
}

// N-160-1: the comparator passes an order-only difference and reports a
// repeated line, a missing line and a changed line.
func TestR160CompareStrict(t *testing.T) {
	want := []string{"A hold", "B5 fail x", "B5 fail y"}
	cases := []struct {
		name string
		got  []string
		ok   bool
	}{
		{"identical", []string{"A hold", "B5 fail x", "B5 fail y"}, true},
		{"order only", []string{"B5 fail y", "A hold", "B5 fail x"}, true},
		{"a repeated line", []string{"A hold", "B5 fail x", "B5 fail x", "B5 fail y"}, false},
		{"a missing line", []string{"A hold", "B5 fail x"}, false},
		{"a changed line", []string{"A hold", "B5 fail x", "B5 fail z"}, false},
	}
	for _, c := range cases {
		diff := r159Diff(c.got, want)
		if ok := len(diff) == 0; ok != c.ok {
			t.Errorf("%s: diff %q, want ok=%v", c.name, diff, c.ok)
		}
	}
	// A line the expectation repeats, present once.
	if diff := r159Diff([]string{"B5 fail x"}, []string{"B5 fail x", "B5 fail x"}); len(diff) != 1 || !strings.Contains(diff[0], "count 1, want 2") {
		t.Errorf("a line the expectation repeats: %q", diff)
	}
	// The messages of a repeated line.
	if diff := r159Diff([]string{"B5 fail x", "B5 fail x"}, []string{"B5 fail x"}); len(diff) != 1 || !strings.Contains(diff[0], "count 2, want 1") {
		t.Errorf("a repeated line: %q", diff)
	}
}
