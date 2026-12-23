package fix

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Protocol-30/stellar-p30-check/internal/report"
	"github.com/Protocol-30/stellar-p30-check/internal/rules"
	"github.com/Protocol-30/stellar-p30-check/internal/walker"
)

const fixtures = "../../testdata/rules/dep-001"

func plan(t *testing.T, dir string) (walker.Result, Plan) {
	t.Helper()
	res, err := walker.Walk(dir, walker.Options{})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Analyze(res, func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(res.Root, filepath.FromSlash(rel)))
	})
	if err != nil {
		t.Fatal(err)
	}
	return res, p
}

func TestAnalyzeFixtures(t *testing.T) {
	cases := map[string][]string{
		"go-legacy":            {"go.mod:5 v0.7.3->v0.8.0"},
		"js-range-old":         {"package.json:5 ^16.0.0->^17.3.0"},
		"js-xdr-only":          {"package.json:5 16.4.0->17.3.0"},
		"rust-tool-old":        {"Cargo.toml:7 28.0.1->30.0.0", "Cargo.toml:8 =0.0.16->=1.0.0"},
		"rust-workspace":       {"Cargo.toml:6 29->30.0.0"},
		"py-requirements":      {"requirements.txt:3 ==16.1.1->==17.0.0"},
		"py-pyproject":         {"pyproject.toml:6 >=16.0,<18->>=17.0.0,<18"},
		"py-poetry-locked":     {"pyproject.toml:7 ^16.1->^17.0.0"},
		"java-maven":           {"pom.xml:8 5.0.0->6.0.0"},
		"java-gradle":          {"build.gradle.kts:6 4.0.1->6.0.0"},
		"java-catalog":         {"gradle/libs.versions.toml:2 5.0.0->6.0.0"},
		"go-modern":            nil,
		"js-modern":            nil,
		"rust-contract-modern": nil,
		"py-modern":            nil,
		"java-modern":          nil,
	}
	for dir, want := range cases {
		t.Run(dir, func(t *testing.T) {
			_, p := plan(t, filepath.Join(fixtures, dir))
			var got []string
			for _, e := range p.Edits {
				got = append(got, fmt.Sprintf("%s:%d %s->%s", e.Path, e.Line, e.From, e.To))
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("edits = %q, want %q", got, want)
			}
		})
	}
}

func TestAnalyzeNotes(t *testing.T) {
	_, p := plan(t, filepath.Join(fixtures, "go-deprecated"))
	if len(p.Edits) != 0 || len(p.Notes) != 1 || !strings.Contains(p.Notes[0].Message, "new module path") {
		t.Errorf("plan = %+v", p)
	}
	_, p = plan(t, filepath.Join(fixtures, "rust-git"))
	if len(p.Edits) != 0 || len(p.Notes) != 1 || !strings.Contains(p.Notes[0].Message, "comes from git") {
		t.Errorf("plan = %+v", p)
	}
}

func TestBumpSpec(t *testing.T) {
	cases := map[string]string{
		"^16.0.0": "^17.3.0", "~16.4.0": "~17.3.0", "16.4.0": "17.3.0", ">=16.0.0": ">=17.3.0",
		"17.x": "^17.3.0", ">=16, <18": ">=17.3.0, <18",
	}
	for in, want := range cases {
		if got, ok := bumpSpec(in, "17.3.0", "^"); !ok || got != want {
			t.Errorf("bumpSpec(%q) = %q, %v; want %q", in, got, ok, want)
		}
	}
	for _, in := range []string{">=16, <17", "<17.3.0"} {
		if got, ok := bumpSpec(in, "17.3.0", "^"); ok {
			t.Errorf("bumpSpec(%q) = %q, want a refusal (upper bound)", in, got)
		}
	}
	if _, ok := bumpPySpec(">=16,<17", "17.0.0", false); ok {
		t.Error("bumpPySpec should refuse an upper bound below the target")
	}
}

// copyDir copies a fixture into a temporary directory.
func copyDir(t *testing.T, src string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// TestApplyThenScanIsClean applies the plan to copies of fixtures without
// lockfiles and checks that P30-DEP-001 has nothing left to report.
func TestApplyThenScanIsClean(t *testing.T) {
	for _, dir := range []string{"go-legacy", "js-range-old", "js-xdr-only", "rust-tool-old", "rust-workspace", "py-requirements", "py-pyproject", "java-maven", "java-catalog"} {
		t.Run(dir, func(t *testing.T) {
			tmp := copyDir(t, filepath.Join(fixtures, dir))
			res, p := plan(t, tmp)
			if err := Apply(res.Root, p.Edits); err != nil {
				t.Fatal(err)
			}
			res, err := walker.Walk(tmp, walker.Options{})
			if err != nil {
				t.Fatal(err)
			}
			out, err := rules.Dependencies{}.Check(context.Background(), rules.Input{
				Files:    res.Files,
				ReadFile: func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(res.Root, filepath.FromSlash(rel))) },
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range out.Findings {
				if f.Severity != report.SeverityInfo {
					t.Errorf("after fix: %s:%d %s %s", f.Path, f.Line, f.Severity, f.Message)
				}
			}
		})
	}
}

func TestApplyRefusesAChangedFile(t *testing.T) {
	tmp := copyDir(t, filepath.Join(fixtures, "go-legacy"))
	res, p := plan(t, tmp)
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Apply(res.Root, p.Edits); err == nil || !strings.Contains(err.Error(), "changed since it was read") {
		t.Errorf("Apply on a changed file = %v", err)
	}
}
