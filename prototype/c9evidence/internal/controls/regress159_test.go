package controls

// Review 159 B-159-1 regressions through the actual B5 (tool record §14.3,
// R-A): each case runs collect.Collect on the LC5-0 fixture (R_f and its
// dependency Q) plus a fixture GOROOT with standard library packages, with
// the fake caller and the type check on. The third call's output has the
// shape cmd/go gives a standard library importer of a vendored package: the
// resolved path in Imports and the source path in ImportMap. The
// expectations were written before the fix (§14.3), as the complete set of
// check lines; only existing APIs are used, so the cases also run on the
// implementation before the fix.

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/collect"
	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/cond"
	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/judge"
	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/modsnap"
	"github.com/XKHoshizora/specmetry/prototype/c9evidence/internal/spec"
)

const (
	r159S      = "c9fix/s"
	r159T      = "c9fix/t"
	r159Raw    = "golang.org/x/c9fix/v"
	r159Vendor = "vendor/golang.org/x/c9fix/v"
	r159RawW   = "golang.org/x/c9fix/w"
	r159VendW  = "vendor/golang.org/x/c9fix/w"
	r159Kind   = "import outside standard library and x/sys"
)

// r159Pkg is one record of the third call's output.
type r159Pkg struct {
	ImportPath string            `json:"ImportPath"`
	Dir        string            `json:"Dir"`
	Name       string            `json:"Name"`
	Standard   bool              `json:"Standard,omitempty"`
	Module     json.RawMessage   `json:"Module,omitempty"`
	GoFiles    []string          `json:"GoFiles,omitempty"`
	Imports    []string          `json:"Imports,omitempty"`
	ImportMap  map[string]string `json:"ImportMap,omitempty"`
}

// r159Case is one case: the fixture's files (relative to the fixture root;
// "goroot/src/..." is the standard library) and the third call's records,
// built from the prepared paths.
type r159Case struct {
	files map[string]string
	list  func(s *rfSetup) []r159Pkg
}

const r159CgoFile = "//go:build cgo\n\npackage s\n\nimport (\n\t\"C\"\n\t_ \"errors\"\n\n\t_ \"golang.org/x/c9fix/v\"\n\t_ \"golang.org/x/sys/unix\"\n)\n"

// r159Base is the healthy fixture: c9fix/s imports the vendored package in
// a.go (every condition) and in c_cgo.go (production-cgo1 only), which also
// imports "C", errors and golang.org/x/sys/unix.
func r159Base() map[string]string {
	files := map[string]string{
		"rf/main.go":                                  "package main\n\nimport (\n\t\"c9fix/s\"\n\t\"example.com/q\"\n)\n\nfunc main() { _, _ = q.V, s.W }\n",
		"goroot/src/c9fix/s/s.go":                     "package s\n\n// W is used by the main package.\nconst W = 1\n",
		"goroot/src/c9fix/s/a.go":                     "package s\n\nimport v \"golang.org/x/c9fix/v\"\n\n// X uses the vendored package.\nconst X = v.V\n",
		"goroot/src/c9fix/s/c_cgo.go":                 r159CgoFile,
		"goroot/src/vendor/golang.org/x/c9fix/v/v.go": "package v\n\n// V is the vendored package's only declaration.\nconst V = 1\n",
		"modcache/example.com/q@v1.0.0/go.mod":        qFiles["go.mod"],
		"modcache/example.com/q@v1.0.0/q.go":          qFiles["q.go"],
		"rf/go.mod":                                   rfFiles()["go.mod"],
		"rf/go.sum":                                   rfFiles()["go.sum"],
	}
	return files
}

func (s *rfSetup) stdDir(ip string) string {
	return filepath.Join(s.goroot, "src", filepath.FromSlash(ip))
}

func (s *rfSetup) r159Q() r159Pkg {
	mod := fmt.Sprintf(`{"Path":%q,"Version":"v1.0.0","Dir":%q,"GoVersion":"1.22","Sum":%q,"GoModSum":%q}`, qModule, s.q, qH1, qGoModH1)
	return r159Pkg{ImportPath: qModule, Dir: s.q, Name: "q", Module: json.RawMessage(mod), GoFiles: []string{"q.go"}}
}

func (s *rfSetup) r159Main(imports ...string) r159Pkg {
	mod := fmt.Sprintf(`{"Path":%q,"Main":true,"Dir":%q,"GoVersion":"1.22"}`, rfModule, s.rf)
	imps := append([]string{qModule}, imports...)
	sort.Strings(imps)
	return r159Pkg{ImportPath: rfModule, Dir: s.rf, Name: "main", Module: json.RawMessage(mod), GoFiles: []string{"main.go"}, Imports: imps}
}

func (s *rfSetup) r159V() r159Pkg {
	return r159Pkg{ImportPath: r159Vendor, Dir: s.stdDir(r159Vendor), Name: "v", Standard: true, GoFiles: []string{"v.go"}}
}

func (s *rfSetup) r159S(goFiles []string, imports []string, importMap map[string]string) r159Pkg {
	return r159Pkg{ImportPath: r159S, Dir: s.stdDir(r159S), Name: "s", Standard: true, GoFiles: goFiles, Imports: imports, ImportMap: importMap}
}

// r159Healthy are the healthy records: the vendored package, Q, c9fix/s
// with its ImportMap, and the main package.
func r159Healthy(s *rfSetup) []r159Pkg {
	return []r159Pkg{s.r159V(), s.r159Q(),
		s.r159S([]string{"a.go", "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor}),
		s.r159Main(r159S)}
}

func r159ListOutput(pkgs []r159Pkg) ([]byte, error) {
	var b strings.Builder
	for _, p := range pkgs {
		out, err := json.MarshalIndent(p, "", "\t")
		if err != nil {
			return nil, err
		}
		b.Write(out)
		b.WriteString("\n")
	}
	return []byte(b.String()), nil
}

// r159Run prepares the case's fixture and runs one configuration's
// collection on it. It returns the result and the case's normalizer.
func r159Run(t *testing.T, e *Env, name string, c r159Case, cfg spec.Config) (*collect.Result, Norm, *rfSetup) {
	t.Helper()
	fx, err := prepare(e, "R159 "+name, c.files)
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	t.Cleanup(func() {
		if err := fx.cleanup(); err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})
	s := &rfSetup{root: fx.dir, rf: filepath.Join(fx.dir, "rf"), q: filepath.Join(fx.dir, "modcache", "example.com", "q@v1.0.0"),
		goroot: filepath.Join(fx.dir, "goroot"), cfg: cfg}
	resp := s.responses(lc5Case{name: name})
	list, err := r159ListOutput(c.list(s))
	if err != nil {
		t.Fatalf("list output: %v", err)
	}
	resp[spec.CallList] = collect.FakeResponse{Stdout: list}
	clock := &fakeClock{t: time.Unix(1_000_000, 0)}
	b := collect.NewBudget(clock, clock.Now(), 120*time.Second)
	fake := &collect.Fake{Clock: clock, Advance: clock.Advance, Responses: resp}
	res := collect.Collect(collect.Options{
		Config: cfg, R: s.rf, Invoker: fake, Budget: b, Guard: func() collect.GuardValues { return s.guardValues(spec.ToolVersion) },
		FS: modsnap.OS{}, MainModule: rfModule, SkipDirs: spec.RepoSkipDirs, Rec: &collect.MemRecorder{}, TypeCheck: e.TypeCheck,
	})
	return res, normalizer(cfg.String(), fx.dir), s
}

// r159Lines are the configuration's check lines, failures with their
// detail, sorted.
func r159Lines(c *judge.Checks, norm Norm) []string {
	var out []string
	for _, it := range c.Snapshot() {
		if it.Result.Status != judge.Fail {
			out = append(out, it.ID+" "+it.Result.Status.String())
			continue
		}
		for _, f := range it.Result.Failures {
			out = append(out, norm(fmt.Sprintf("%s fail %s %s %s %s @ %s: %s", it.ID, f.Class, f.Item, f.Kind, f.Source, f.Site, f.Detail)))
		}
	}
	for _, d := range c.Defects() {
		out = append(out, "defect "+d)
	}
	sort.Strings(out)
	return out
}

// r159Want is the expected set: every check holds, except that B5 has the
// given failures and S and K are then not evaluated.
func r159Want(b5 ...string) []string {
	var out []string
	for _, id := range collect.CheckIDs() {
		switch {
		case len(b5) > 0 && id == "B5":
			out = append(out, b5...)
		case len(b5) > 0 && (id == "S" || id == "K"):
			out = append(out, id+" unevaluated")
		default:
			out = append(out, id+" hold")
		}
	}
	sort.Strings(out)
	return out
}

// r159J3 is one B5 failure line of step 5.
func r159J3(item, file, condition, kind, detail string) string {
	return fmt.Sprintf("B5 fail J-3 %s %s real @ step 5 %s %s %s: %s", item, kind, item, file, condition, detail)
}

func r159Compare(t *testing.T, got, want []string) {
	t.Helper()
	for _, d := range r159Diff(got, want) {
		t.Error(d)
	}
}

// r159Diff compares two line lists as sorted sequences (Review 160
// N-160-1): an order-only difference is none, and every other difference,
// a repeated line included, is reported, one message per line whose count
// differs.
func r159Diff(got, want []string) []string {
	g := append([]string(nil), got...)
	w := append([]string(nil), want...)
	sort.Strings(g)
	sort.Strings(w)
	same := len(g) == len(w)
	for i := 0; same && i < len(g); i++ {
		same = g[i] == w[i]
	}
	if same {
		return nil
	}
	count := map[string][2]int{}
	for _, x := range g {
		c := count[x]
		c[0]++
		count[x] = c
	}
	for _, x := range w {
		c := count[x]
		c[1]++
		count[x] = c
	}
	lines := make([]string, 0, len(count))
	for x := range count {
		lines = append(lines, x)
	}
	sort.Strings(lines)
	var out []string
	for _, x := range lines {
		switch c := count[x]; {
		case c[0] == c[1]:
		case c[1] == 0:
			out = append(out, fmt.Sprintf("unexpected (%d): %s", c[0], x))
		case c[0] == 0:
			out = append(out, fmt.Sprintf("missing (%d):    %s", c[1], x))
		default:
			out = append(out, fmt.Sprintf("count %d, want %d: %s", c[0], c[1], x))
		}
	}
	if len(out) == 0 {
		// Sorted sequences that differ always differ in some count; never
		// pass a difference silently.
		out = append(out, "the sorted line sequences differ")
	}
	return out
}

func r159Config(t *testing.T, e *Env, i int) spec.Config {
	t.Helper()
	cfgs := spec.ConfigsFor(e.GOOS)
	if len(cfgs) < 2 {
		t.Fatalf("GOOS %s has %d configurations", e.GOOS, len(cfgs))
	}
	return cfgs[i]
}

func r159Map(m map[string]string, add map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = v
	}
	for k, v := range add {
		out[k] = v
	}
	return out
}

// H1 and H2: the healthy fixture holds through B5, S and K; the file
// compiled only in production-cgo1 uses c9fix/s's mapping, and its edges
// were judged.
func TestR159H1H2Healthy(t *testing.T) {
	e, _ := newEnv(t)
	res, norm, _ := r159Run(t, e, "H1", r159Case{files: r159Base(), list: r159Healthy}, r159Config(t, e, 0))
	r159Compare(t, r159Lines(res.Checks, norm), r159Want())

	// H2: c_cgo.go is a cgo file of production-cgo1 only.
	if res.Analysis == nil {
		t.Fatal("B5 did not run")
	}
	var sp *cond.Pkg
	for p := range res.Analysis.Cond.Classes {
		if p.ImportPath == r159S {
			sp = p
		}
	}
	if sp == nil {
		t.Fatal("c9fix/s was not classified")
	}
	byCond := res.Analysis.Cond.Classes[sp]
	for _, c := range []string{"analysis", "production-cgo0"} {
		cl := byCond[c]
		if contains(cl.GoFiles, "c_cgo.go") || contains(cl.CgoFiles, "c_cgo.go") {
			t.Errorf("%s compiles c_cgo.go: %v %v", c, cl.GoFiles, cl.CgoFiles)
		}
	}
	if cl := byCond["production-cgo1"]; strings.Join(cl.CgoFiles, ",") != "c_cgo.go" || !contains(cl.Imports["c_cgo.go"], r159Raw) {
		t.Errorf("production-cgo1: CgoFiles %v, imports %v", cl.CgoFiles, cl.Imports["c_cgo.go"])
	}
	for _, f := range res.Checks.Failures() {
		if strings.Contains(f.Site, "c_cgo.go") {
			t.Errorf("a failure on c_cgo.go: %v", f)
		}
	}
}

// N1: c9fix/t has no mapping of its own; c9fix/s's mapping is not lent to
// it, so t's production-cgo1 file keeps the original J-3.
func TestR159N1AnotherPackage(t *testing.T) {
	e, _ := newEnv(t)
	files := r159Base()
	files["rf/main.go"] = "package main\n\nimport (\n\t\"c9fix/s\"\n\t\"c9fix/t\"\n\t\"example.com/q\"\n)\n\nfunc main() { _, _, _ = q.V, s.W, t.T }\n"
	files["goroot/src/c9fix/t/t.go"] = "package t\n\n// T is used by the main package.\nconst T = 1\n"
	files["goroot/src/c9fix/t/t_cgo.go"] = "//go:build cgo\n\npackage t\n\nimport (\n\t\"C\"\n\n\t_ \"golang.org/x/c9fix/v\"\n)\n"
	list := func(s *rfSetup) []r159Pkg {
		tp := r159Pkg{ImportPath: r159T, Dir: s.stdDir(r159T), Name: "t", Standard: true, GoFiles: []string{"t.go"}}
		return []r159Pkg{s.r159V(), s.r159Q(),
			s.r159S([]string{"a.go", "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor}),
			tp, s.r159Main(r159S, r159T)}
	}
	res, norm, _ := r159Run(t, e, "N1", r159Case{files: files, list: list}, r159Config(t, e, 0))
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(r159J3(r159T, "t_cgo.go", "production-cgo1", r159Kind, r159Raw)))
}

// N2: in the GOOS's second configuration c9fix/s's analysis files do not
// import the vendored package, so the third call has no mapping there; the
// first configuration's mapping is not lent to it.
func TestR159N2AnotherConfiguration(t *testing.T) {
	e, _ := newEnv(t)
	cfg1, cfg2 := r159Config(t, e, 0), r159Config(t, e, 1)
	arch := "a_" + cfg1.GOARCH + ".go"
	files := r159Base()
	files["goroot/src/c9fix/s/"+arch] = files["goroot/src/c9fix/s/a.go"]
	delete(files, "goroot/src/c9fix/s/a.go")

	list1 := func(s *rfSetup) []r159Pkg {
		return []r159Pkg{s.r159V(), s.r159Q(),
			s.r159S([]string{arch, "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor}),
			s.r159Main(r159S)}
	}
	res, norm, _ := r159Run(t, e, "N2 first", r159Case{files: files, list: list1}, cfg1)
	r159Compare(t, r159Lines(res.Checks, norm), r159Want())

	list2 := func(s *rfSetup) []r159Pkg {
		return []r159Pkg{s.r159Q(), s.r159S([]string{"s.go"}, nil, nil), s.r159Main(r159S)}
	}
	res, norm, _ = r159Run(t, e, "N2 second", r159Case{files: files, list: list2}, cfg2)
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(r159J3(r159S, "c_cgo.go", "production-cgo1", r159Kind, r159Raw)))
}

// N3: c9fix/s maps the source path to a third-party package: not the
// vendor path, not a standard library package, not in GOROOT, on each of
// the three edges.
func TestR159N3ThirdPartyTarget(t *testing.T) {
	e, _ := newEnv(t)
	list := func(s *rfSetup) []r159Pkg {
		return []r159Pkg{s.r159Q(),
			s.r159S([]string{"a.go", "s.go"}, []string{qModule}, map[string]string{r159Raw: qModule}),
			s.r159Main(r159S)}
	}
	res, norm, s := r159Run(t, e, "N3", r159Case{files: r159Base(), list: list}, r159Config(t, e, 0))
	d := r159Raw + " -> " + qModule
	dir := norm(fmt.Sprintf("%s; Dir %s, want %s", d, s.q, s.stdDir(qModule)))
	var want []string
	for _, edge := range [][2]string{{"a.go", "production-cgo0"}, {"a.go", "production-cgo1"}, {"c_cgo.go", "production-cgo1"}} {
		want = append(want,
			r159J3(r159S, edge[0], edge[1], "mapped import is not the standard library vendor path", d),
			r159J3(r159S, edge[0], edge[1], "mapped import target is not a standard library package", d),
			r159J3(r159S, edge[0], edge[1], "mapped import target directory differs", dir))
	}
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(want...))
}

// N4: c9fix/s's ImportMap also maps a path that only c_cgo.go imports to a
// target that is neither in Imports nor in the package table.
func TestR159N4MissingTarget(t *testing.T) {
	e, _ := newEnv(t)
	files := r159Base()
	files["goroot/src/c9fix/s/c_cgo.go"] = strings.Replace(r159CgoFile, "\t_ \"golang.org/x/sys/unix\"\n", "\t_ \"golang.org/x/c9fix/w\"\n\t_ \"golang.org/x/sys/unix\"\n", 1)
	list := func(s *rfSetup) []r159Pkg {
		return []r159Pkg{s.r159V(), s.r159Q(),
			s.r159S([]string{"a.go", "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor, r159RawW: r159VendW}),
			s.r159Main(r159S)}
	}
	res, norm, _ := r159Run(t, e, "N4", r159Case{files: files, list: list}, r159Config(t, e, 0))
	d := r159RawW + " -> " + r159VendW
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(
		r159J3(r159S, "c_cgo.go", "production-cgo1", "mapped import not in the importer's Imports", d),
		r159J3(r159S, "c_cgo.go", "production-cgo1", "mapped import target not listed", d)))
}

// N5: the target's identity conflicts: its Dir is outside GOROOT (the same
// file content, so the type check still holds).
func TestR159N5TargetIdentity(t *testing.T) {
	e, _ := newEnv(t)
	var elsewhere string
	list := func(s *rfSetup) []r159Pkg {
		v := s.r159V()
		elsewhere = filepath.Join(s.root, "elsewhere", "golang.org", "x", "c9fix", "v")
		v.Dir = elsewhere
		return []r159Pkg{v, s.r159Q(),
			s.r159S([]string{"a.go", "s.go"}, []string{r159Vendor}, map[string]string{r159Raw: r159Vendor}),
			s.r159Main(r159S)}
	}
	files := r159Base()
	files["elsewhere/golang.org/x/c9fix/v/v.go"] = files["goroot/src/vendor/golang.org/x/c9fix/v/v.go"]
	res, norm, s := r159Run(t, e, "N5", r159Case{files: files, list: list}, r159Config(t, e, 0))
	dir := norm(fmt.Sprintf("%s -> %s; Dir %s, want %s", r159Raw, r159Vendor, elsewhere, s.stdDir(r159Vendor)))
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(
		r159J3(r159S, "a.go", "production-cgo0", "mapped import target directory differs", dir),
		r159J3(r159S, "a.go", "production-cgo1", "mapped import target directory differs", dir),
		r159J3(r159S, "c_cgo.go", "production-cgo1", "mapped import target directory differs", dir)))
}

// N6: a real third-party import without a mapping keeps the original J-3;
// errors, golang.org/x/sys/unix and "C" (production-cgo1) stay allowed.
func TestR159N6RealThirdParty(t *testing.T) {
	e, _ := newEnv(t)
	files := r159Base()
	files["goroot/src/c9fix/s/x_cgo.go"] = "//go:build cgo\n\npackage s\n\nimport (\n\t\"C\"\n\n\t_ \"example.com/x\"\n)\n"
	res, norm, _ := r159Run(t, e, "N6", r159Case{files: files, list: r159Healthy}, r159Config(t, e, 0))
	r159Compare(t, r159Lines(res.Checks, norm), r159Want(r159J3(r159S, "x_cgo.go", "production-cgo1", r159Kind, "example.com/x")))
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
