package cond

// Review 159 B-159-1, unit cases of step 5 (tool record §14.3, R-B): every
// condition of a mapped import (§14.2 rule 2, items 1 to 6) fails on its
// own, and the original rule keeps judging every other import. These cases
// use the fields the fix adds, so they do not compile before it.

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/judge"
	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/modsnap"
)

const (
	s5Raw    = "golang.org/x/c9/v"
	s5Vendor = "vendor/golang.org/x/c9/v"
	s5Kind   = "import outside standard library and x/sys"
)

// s5Files: a.go imports the vendored package under every condition;
// c_cgo.go (production-cgo1 only) also imports "C", errors and
// golang.org/x/sys/unix.
var s5Files = map[string]string{
	"a.go":     "package s\n\nimport _ \"golang.org/x/c9/v\"\n",
	"c_cgo.go": "//go:build cgo\n\npackage s\n\nimport (\n\t\"C\"\n\t_ \"errors\"\n\n\t_ \"golang.org/x/c9/v\"\n\t_ \"golang.org/x/sys/unix\"\n)\n",
}

// s5Edges are the three edges of the vendored import in s5Files.
var s5Edges = [][2]string{{"a.go", "production-cgo0"}, {"a.go", "production-cgo1"}, {"c_cgo.go", "production-cgo1"}}

func s5Lines(fs []judge.Failure) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Class.String()+"|"+f.Item+"|"+f.Site+"|"+f.Kind+"|"+f.Detail)
	}
	sort.Strings(out)
	return out
}

// s5Want is the expected failure on each of the three edges.
func s5Want(item string, kinds ...[2]string) []string {
	var out []string
	for _, e := range s5Edges {
		for _, k := range kinds {
			out = append(out, "J-3|"+item+"|step 5 "+item+" "+e[0]+" "+e[1]+"|"+k[0]+"|"+k[1])
		}
	}
	sort.Strings(out)
	return out
}

func TestStep5VendorEdges(t *testing.T) {
	goroot := t.TempDir()
	stdDir := filepath.Join(goroot, "src", "s")
	write(t, stdDir, s5Files)
	vendorDir := filepath.Join(goroot, "src", filepath.FromSlash(s5Vendor))
	d := s5Raw + " -> " + s5Vendor
	healthyTable := func() map[string]Listed {
		return map[string]Listed{s5Vendor: {Standard: true, Dir: vendorDir}}
	}
	healthyRes := func() *Resolution {
		return &Resolution{Imports: []string{s5Vendor}, ImportMap: map[string]string{s5Raw: s5Vendor}}
	}
	other := filepath.Join(t.TempDir(), "v")
	uDir := filepath.Join(goroot, "src", "vendor", "golang.org", "x", "c9", "u")
	// Review 160 B-159-1-R (tool record §15.3, R-B′): a target outside the
	// standard library.
	const out = "example.com/outside"
	dOut := s5Raw + " -> " + out
	outRes := func() *Resolution { return &Resolution{ImportMap: map[string]string{s5Raw: out}} }
	cases := []struct {
		name   string
		kind   Kind
		res    *Resolution
		table  map[string]Listed
		goroot string
		want   []string
	}{
		{name: "healthy", res: healthyRes(), table: healthyTable(), goroot: goroot},
		{name: "no resolution (before the fix)", table: healthyTable(), goroot: goroot,
			want: s5Want("s", [2]string{s5Kind, s5Raw})},
		{name: "ImportMap without the source path", res: &Resolution{Imports: []string{s5Vendor}}, table: healthyTable(), goroot: goroot,
			want: s5Want("s", [2]string{s5Kind, s5Raw})},
		{name: "item 1: a non-standard importer", kind: XSys, res: healthyRes(), table: healthyTable(), goroot: goroot,
			want: s5Want("s", [2]string{"mapped import of a non-standard importer", d})},
		{name: "item 2: not vendor/ plus the source path",
			res:   &Resolution{Imports: []string{"vendor/golang.org/x/c9/u"}, ImportMap: map[string]string{s5Raw: "vendor/golang.org/x/c9/u"}},
			table: map[string]Listed{"vendor/golang.org/x/c9/u": {Standard: true, Dir: uDir}}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import is not the standard library vendor path", s5Raw + " -> vendor/golang.org/x/c9/u"})},
		{name: "item 3: not in Imports", res: &Resolution{ImportMap: map[string]string{s5Raw: s5Vendor}}, table: healthyTable(), goroot: goroot,
			want: s5Want("s", [2]string{"mapped import not in the importer's Imports", d})},
		{name: "item 4: not listed", res: healthyRes(), table: map[string]Listed{}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import target not listed", d})},
		{name: "item 4: listed more than once", res: healthyRes(), table: map[string]Listed{s5Vendor: {Duplicate: true}}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import target listed more than once", d})},
		{name: "item 5: not Standard", res: healthyRes(), table: map[string]Listed{s5Vendor: {Dir: vendorDir}}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import target is not a standard library package", d})},
		{name: "item 5: with a Module", res: healthyRes(), table: map[string]Listed{s5Vendor: {Standard: true, HasModule: true, Dir: vendorDir}}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import target is not a standard library package", d})},
		{name: "item 6: another directory", res: healthyRes(), table: map[string]Listed{s5Vendor: {Standard: true, Dir: other}}, goroot: goroot,
			want: s5Want("s", [2]string{"mapped import target directory differs", d + "; Dir " + other + ", want " + vendorDir})},
		{name: "item 6: GOROOT empty", res: healthyRes(), table: healthyTable(), goroot: "",
			want: s5Want("s", [2]string{"mapped import target directory differs",
				d + "; Dir " + vendorDir + ", want " + filepath.Join("src", filepath.FromSlash(s5Vendor))})},
		// B-159-1-R: a non-standard importer does not cut the edge's other
		// checks short. With no unique target, items 5 and 6 are not
		// judged; with one, they are, whatever failed before.
		{name: "items 1 to 4 together", kind: XSys, res: outRes(), table: map[string]Listed{}, goroot: goroot,
			want: s5Want("s",
				[2]string{"mapped import of a non-standard importer", dOut},
				[2]string{"mapped import is not the standard library vendor path", dOut},
				[2]string{"mapped import not in the importer's Imports", dOut},
				[2]string{"mapped import target not listed", dOut})},
		{name: "items 1 and 4: listed more than once", kind: XSys, res: healthyRes(), table: map[string]Listed{s5Vendor: {Duplicate: true}}, goroot: goroot,
			want: s5Want("s",
				[2]string{"mapped import of a non-standard importer", d},
				[2]string{"mapped import target listed more than once", d})},
		{name: "items 1 to 6 with a unique target", kind: XSys, res: outRes(), table: map[string]Listed{out: {HasModule: true, Dir: other}}, goroot: goroot,
			want: s5Want("s",
				[2]string{"mapped import of a non-standard importer", dOut},
				[2]string{"mapped import is not the standard library vendor path", dOut},
				[2]string{"mapped import not in the importer's Imports", dOut},
				[2]string{"mapped import target is not a standard library package", dOut},
				[2]string{"mapped import target directory differs", dOut + "; Dir " + other + ", want " + filepath.Join(goroot, "src", filepath.FromSlash(out))})},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kind := Std
			if c.kind != 0 {
				kind = c.kind
			}
			p := &Pkg{ImportPath: "s", Dir: stdDir, Kind: kind, Src: PlainSource{P: modsnap.NewPlain(modsnap.OS{}, "std"), Dir: stdDir, RelDir: "s"}, Resolution: c.res}
			res := Check(Input{Target: target("linux", "amd64"), Packages: []*Pkg{p}, RelDir: map[*Pkg]string{}, Table: c.table, GOROOT: c.goroot})
			if !res.Complete || !res.Evaluated[5] || len(res.Read) > 0 {
				t.Fatalf("incomplete: %v", res.Read)
			}
			if got, want := strings.Join(s5Lines(res.Steps[5]), "\n"), strings.Join(c.want, "\n"); got != want {
				t.Errorf("step 5:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// A mapping is the importer's own: another package's mapping of the same
// source path is not lent to an importer without one.
func TestStep5MappingNotLent(t *testing.T) {
	goroot := t.TempDir()
	sDir, tDir := filepath.Join(goroot, "src", "s"), filepath.Join(goroot, "src", "t")
	write(t, sDir, s5Files)
	write(t, tDir, map[string]string{"t.go": "package t\n\nimport _ \"golang.org/x/c9/v\"\n"})
	plain := modsnap.NewPlain(modsnap.OS{}, "std")
	sp := &Pkg{ImportPath: "s", Dir: sDir, Kind: Std, Src: PlainSource{P: plain, Dir: sDir, RelDir: "s"},
		Resolution: &Resolution{Imports: []string{s5Vendor}, ImportMap: map[string]string{s5Raw: s5Vendor}}}
	tp := &Pkg{ImportPath: "t", Dir: tDir, Kind: Std, Src: PlainSource{P: plain, Dir: tDir, RelDir: "t"}, Resolution: &Resolution{}}
	table := map[string]Listed{s5Vendor: {Standard: true, Dir: filepath.Join(goroot, "src", filepath.FromSlash(s5Vendor))}}
	res := Check(Input{Target: target("linux", "amd64"), Packages: []*Pkg{sp, tp}, RelDir: map[*Pkg]string{}, Table: table, GOROOT: goroot})
	want := []string{
		"J-3|t|step 5 t t.go production-cgo0|" + s5Kind + "|" + s5Raw,
		"J-3|t|step 5 t t.go production-cgo1|" + s5Kind + "|" + s5Raw,
	}
	if got := s5Lines(res.Steps[5]); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("step 5:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The original rule's boundaries on unmapped imports, edge by edge: a
// standard library path, golang.org/x/sys and its subpackages, "C" only
// with cgo, and a real third-party path.
func TestStep5OriginalRule(t *testing.T) {
	p := &Pkg{ImportPath: "s", Kind: Std, Resolution: &Resolution{ImportMap: map[string]string{s5Raw: s5Vendor}}}
	cases := []struct {
		imp  string
		cgo  bool
		fail bool
	}{
		{"errors", false, false},
		{"golang.org/x/sys", false, false},
		{"golang.org/x/sys/unix", false, false},
		{"C", true, false},
		{"C", false, true},
		{"example.com/x", true, true},
		{"golang.org/x/c9/w", true, true}, // an unmapped vendored-looking path
	}
	for _, c := range cases {
		got := edge5(Input{}, p, c.imp, c.cgo)
		if c.fail != (len(got) == 1) || (c.fail && (got[0].kind != s5Kind || got[0].detail != c.imp)) || (!c.fail && len(got) != 0) {
			t.Errorf("%q cgo=%v: %v", c.imp, c.cgo, got)
		}
	}
}
