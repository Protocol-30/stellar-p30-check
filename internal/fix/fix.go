// Package fix plans, and on request applies, the manifest edits that move a
// project's Stellar SDKs to their first Protocol 30 release. It edits only
// the version text on the line that declares a dependency, never runs a
// package manager, and leaves lockfiles to the package manager: the plan
// says which command refreshes them.
package fix

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Protocol-30/stellar-p30-check/internal/deps"
	"github.com/Protocol-30/stellar-p30-check/internal/walker"
)

// Edit replaces one line of one manifest.
type Edit struct {
	Path     string // slash-separated, relative to the root
	Line     int
	Old, New string // the whole line, before and after
	Package  string
	From, To string // versions, for the summary
}

// Note is something the fixer will not change by itself.
type Note struct {
	Path    string
	Line    int
	Message string
}

// Plan is the outcome of Analyze.
type Plan struct {
	Edits []Edit
	Notes []Note
	Then  []string // commands to run afterwards, one per affected directory and tool
}

// targets are the first releases with Protocol 30 support for each package
// the fixer knows how to bump (docs/evidence.md E10, E12, E24-E26, E28, E29).
var targets = map[deps.Ecosystem]map[string]string{
	deps.Go:    {"github.com/stellar/go-stellar-sdk": "0.8.0"},
	deps.NPM:   {"@stellar/stellar-sdk": "17.3.0"},
	deps.Cargo: {"stellar-xdr": "30.0.0", "stellar-strkey": "1.0.0", "soroban-sdk": "30.0.0", "soroban-env-host": "30.0.0"},
	deps.PyPI:  {"stellar-sdk": "17.0.0"},
	deps.Maven: {"network.lightsail:stellar-sdk": "6.0.0"},
}

// replaceBy names packages that need a different package, not a version bump.
var replaceBy = map[string]string{
	"github.com/stellar/go": "github.com/stellar/go-stellar-sdk v0.8.0 (a new module path: update the imports too)",
	"@stellar/stellar-base": "@stellar/stellar-sdk 17.3.0, which bundles the base library",
	"stellar-sdk@npm":       "@stellar/stellar-sdk 17.3.0",
	"stellar-base":          "@stellar/stellar-sdk 17.3.0",
}

// needsFix reports whether a version lacks a Protocol 30 capability.
func needsFix(eco deps.Ecosystem, name string, v deps.Version) bool {
	a, ok := deps.Assess(eco, name, v)
	if !ok {
		return false
	}
	ledgerOK := a.LedgerXDR == deps.Yes || a.LedgerXDR == deps.NotApplicable
	return !(ledgerOK && a.MuxedContract == deps.Yes) && a.LedgerXDR != deps.Unknown
}

// Analyze plans the edits for the manifests the walker found.
func Analyze(res walker.Result, read func(rel string) ([]byte, error)) (Plan, error) {
	var p Plan
	then := map[string]bool{}
	addThen := func(dir, cmd string) {
		key := cmd + " (in " + dir + ")"
		if !then[key] {
			then[key] = true
			p.Then = append(p.Then, key)
		}
	}
	for _, f := range res.Files {
		if f.Category != walker.CategoryManifest {
			continue
		}
		data, err := read(f.Path)
		if err != nil {
			p.Notes = append(p.Notes, Note{Path: f.Path, Message: "not read: " + err.Error()})
			continue
		}
		lines := strings.Split(string(data), "\n")
		dir := path.Dir(f.Path)
		edit := func(eco deps.Ecosystem, name string, line int, oldSpec, newSpec, from, to string) bool {
			if line < 1 || line > len(lines) || oldSpec == "" {
				return false
			}
			l := lines[line-1]
			i := indexToken(l, oldSpec)
			if i < 0 {
				return false
			}
			p.Edits = append(p.Edits, Edit{Path: f.Path, Line: line, Old: l, New: l[:i] + newSpec + l[i+len(oldSpec):], Package: name, From: from, To: to})
			return true
		}
		note := func(line int, format string, args ...any) {
			p.Notes = append(p.Notes, Note{Path: f.Path, Line: line, Message: fmt.Sprintf(format, args...)})
		}
		switch f.Kind {
		case "go-mod":
			mod, err := deps.ParseGoMod(data)
			if err != nil {
				note(0, "not parsed: %v", err)
				continue
			}
			for _, r := range mod.Requires {
				if by, ok := replaceBy[r.Path]; ok {
					note(r.Line, "%s: replace it with %s", r.Path, by)
					continue
				}
				target, ok := targets[deps.Go][r.Path]
				if !ok {
					continue
				}
				if _, replaced := mod.ReplacementFor(r.Path, r.Version); replaced {
					note(r.Line, "%s is replaced by another module; update the replace directive by hand", r.Path)
					continue
				}
				v, ok := deps.ParseVersion(r.Version)
				if !ok || !needsFix(deps.Go, r.Path, v) {
					continue
				}
				if edit(deps.Go, r.Path, r.Line, r.Version, "v"+target, r.Version, "v"+target) {
					addThen(dir, "go mod tidy")
				}
			}
		case "package-json":
			declared, err := deps.ParsePackageJSON(data)
			if err != nil {
				note(0, "not parsed: %v", err)
				continue
			}
			for _, d := range declared {
				key := d.Name
				if d.Name == "stellar-sdk" {
					key = "stellar-sdk@npm"
				}
				if by, ok := replaceBy[key]; ok {
					note(d.Line, "%s: replace it with %s", d.Name, by)
					continue
				}
				target, ok := targets[deps.NPM][d.Name]
				if !ok {
					continue
				}
				if d.Key != d.Name {
					note(d.Line, "%s is an npm: alias; update it by hand", d.Key)
					continue
				}
				v, kind := deps.ResolveSpec(d.Spec)
				if kind == deps.SpecUnresolved {
					note(d.Line, "%s %q is not a version this tool can change; set it to %s or later by hand", d.Name, d.Spec, target)
					continue
				}
				if !needsFix(deps.NPM, d.Name, v) {
					continue
				}
				newSpec, ok := bumpSpec(d.Spec, target, "^")
				if !ok {
					note(d.Line, "%s %q has an upper bound below %s; widen it by hand", d.Name, d.Spec, target)
					continue
				}
				if edit(deps.NPM, d.Name, d.Line, `"`+d.Spec+`"`, `"`+newSpec+`"`, d.Spec, newSpec) {
					addThen(dir, "npm install")
				}
			}
		case "cargo-toml":
			declared, err := deps.ParseCargoToml(data)
			if err != nil {
				note(0, "not parsed: %v", err)
				continue
			}
			for _, d := range declared {
				target, ok := targets[deps.Cargo][d.Name]
				if !ok || d.Other == "workspace" {
					continue
				}
				if d.Other != "" {
					note(d.Line, "%s comes from %s; point it at a release with Protocol 30 support (%s or later) by hand", d.Name, d.Other, target)
					continue
				}
				v, kind := deps.ResolveCargoReq(d.Spec)
				if kind == deps.SpecUnresolved || !needsFix(deps.Cargo, d.Name, v) {
					continue
				}
				newSpec, ok := bumpSpec(d.Spec, target, "")
				if !ok {
					note(d.Line, "%s %q has an upper bound below %s; widen it by hand", d.Name, d.Spec, target)
					continue
				}
				q := quoteLike(lines, d.Line, d.Spec)
				if edit(deps.Cargo, d.Name, d.Line, q, q[:1]+newSpec+q[:1], d.Spec, newSpec) {
					addThen(dir, "cargo update -p "+d.Name)
				}
			}
		case "py-requirements", "pyproject":
			declared := deps.ParseRequirements(data)
			if f.Kind == "pyproject" {
				declared = deps.ParsePyproject(data)
			}
			for _, d := range declared {
				target, ok := targets[deps.PyPI][d.Name]
				if !ok {
					continue
				}
				v, kind := deps.ResolvePySpec(d.Spec)
				if kind == deps.SpecUnresolved || !needsFix(deps.PyPI, d.Name, v) {
					continue
				}
				newRaw, ok := bumpPySpec(d.Raw, target, d.From == "poetry")
				if !ok {
					note(d.Line, "%s %q has an upper bound below %s; widen it by hand", d.Name, d.Raw, target)
					continue
				}
				if edit(deps.PyPI, d.Name, d.Line, d.Raw, newRaw, d.Raw, newRaw) {
					switch {
					case d.From == "poetry":
						addThen(dir, "poetry lock")
					case f.Kind == "pyproject":
						addThen(dir, "refresh the lockfile, if any (uv lock, pdm lock or pip-compile)")
					default:
						addThen(dir, "pip install -r "+path.Base(f.Path))
					}
				}
			}
		case "maven-pom", "gradle-build", "gradle-catalog":
			var declared []deps.JavaDependency
			switch f.Kind {
			case "maven-pom":
				declared = deps.ParsePom(data)
			case "gradle-build":
				declared = deps.ParseGradle(data)
			default:
				declared = deps.ParseVersionCatalog(data)
			}
			for _, d := range declared {
				target, ok := targets[deps.Maven][d.Coord]
				if !ok {
					continue
				}
				v, kind := deps.ResolveJavaSpec(d.Spec)
				if kind == deps.SpecUnresolved || !needsFix(deps.Maven, d.Coord, v) {
					continue
				}
				// The text to change: the <version> line, a pom property, a
				// catalog [versions] entry, or the coordinate itself.
				line := d.Line
				var old string
				switch {
				case f.Kind == "maven-pom" && strings.HasPrefix(d.Raw, "${"):
					prop := strings.TrimSuffix(strings.TrimPrefix(d.Raw, "${"), "}")
					line = findLine(lines, 0, "<"+prop+">")
					old = ">" + d.Spec + "<"
				case f.Kind == "maven-pom":
					line = findLine(lines, d.Line-1, "<version>")
					old = ">" + d.Spec + "<"
				case d.Ref != "":
					line = findLine(lines, 0, d.Ref)
					old = `"` + d.Spec + `"`
				default:
					old = ":" + d.Spec
				}
				newText := strings.Replace(old, d.Spec, target, 1)
				if edit(deps.Maven, d.Coord, line, old, newText, d.Spec, target) {
					switch f.Kind {
					case "maven-pom":
						addThen(dir, "mvn -q dependency:resolve")
					case "gradle-catalog":
						addThen(path.Dir(dir), "./gradlew dependencies") // the catalog lives in gradle/
					default:
						addThen(dir, "./gradlew dependencies")
					}
				}
			}
		case "npm-lockfile", "cargo-lock", "py-lockfile", "pipfile-lock":
			// Refreshed by the package manager after the manifest edit.
		}
	}
	sort.SliceStable(p.Edits, func(i, j int) bool {
		if p.Edits[i].Path != p.Edits[j].Path {
			return p.Edits[i].Path < p.Edits[j].Path
		}
		return p.Edits[i].Line < p.Edits[j].Line
	})
	return p, nil
}

// bumpSpec rewrites a requirement's lowest version to target, keeping its
// operator. A spec with an upper bound that excludes target is refused.
// defaultOp is used for "17.x"-style specs.
func bumpSpec(spec, target, defaultOp string) (string, bool) {
	first, rest, hasRest := strings.Cut(spec, ",")
	if hasRest && !upperAllows(rest, target) {
		return "", false
	}
	if strings.ContainsAny(spec, "<") && !hasRest {
		if !upperAllows(spec, target) {
			return "", false
		}
	}
	trimmed := strings.TrimSpace(first)
	op := ""
	for _, p := range []string{">=", "^", "~", "="} {
		if strings.HasPrefix(trimmed, p) {
			op = p
			break
		}
	}
	if strings.Contains(trimmed, "x") || strings.Contains(trimmed, "*") {
		op = defaultOp
	}
	out := op + target
	if hasRest {
		out += "," + rest
	}
	// npm ranges with a space ("> =16 <18") are left as they are.
	if strings.Contains(trimmed, " ") {
		return "", false
	}
	return out, true
}

// upperAllows reports whether every "<" or "<=" bound in s admits target.
func upperAllows(s, target string) bool {
	t, _ := deps.ParseVersion(target)
	for _, c := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' }) {
		c = strings.TrimSpace(c)
		if !strings.HasPrefix(c, "<") {
			continue
		}
		strict := !strings.HasPrefix(c, "<=")
		v, ok := deps.ParseVersion(padTo3(strings.TrimLeft(c, "<=")))
		if !ok {
			return false
		}
		if strict && !t.Less(v) || !strict && v.Less(t) {
			return false
		}
	}
	return true
}

// bumpPySpec rewrites "==16.1.1", ">=16.0,<18", "~=16.1" (and Poetry's
// "^16.1") to start at target.
func bumpPySpec(raw, target string, poetry bool) (string, bool) {
	if poetry {
		return bumpSpec(raw, target, "^")
	}
	parts := strings.Split(raw, ",")
	for i, c := range parts {
		c = strings.TrimSpace(c)
		for _, op := range []string{"===", "==", ">=", "~=", ">"} {
			if strings.HasPrefix(c, op) {
				rest := strings.Join(append(parts[:i:i], parts[i+1:]...), ",")
				if rest != "" && !upperAllows(rest, target) {
					return "", false
				}
				if op == ">" {
					op = ">="
				}
				parts[i] = strings.Replace(parts[i], c, op+target, 1)
				return strings.Join(parts, ","), true
			}
		}
	}
	return "", false
}

func padTo3(s string) string {
	for strings.Count(s, ".") < 2 {
		s += ".0"
	}
	return s
}

// quoteLike returns spec wrapped in the quote character that the line uses
// around it.
func quoteLike(lines []string, line int, spec string) string {
	if line >= 1 && line <= len(lines) && strings.Contains(lines[line-1], "'"+spec+"'") {
		return "'" + spec + "'"
	}
	return `"` + spec + `"`
}

// indexToken finds tok in l where it is not part of a longer version
// (so "1.0" does not match inside "11.0.0").
func indexToken(l, tok string) int {
	for from := 0; ; {
		i := strings.Index(l[from:], tok)
		if i < 0 {
			return -1
		}
		i += from
		before := i == 0 || !isVersionByte(l[i-1]) || !isVersionByte(tok[0])
		after := i+len(tok) == len(l) || !isVersionByte(l[i+len(tok)]) || !isVersionByte(tok[len(tok)-1])
		if before && after {
			return i
		}
		from = i + 1
	}
}

func isVersionByte(c byte) bool { return c >= '0' && c <= '9' || c == '.' }

// findLine returns the 1-based number of the first line at or after index
// from (0-based) that contains s, or 0.
func findLine(lines []string, from int, s string) int {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(lines); i++ {
		if strings.Contains(lines[i], s) {
			return i + 1
		}
	}
	return 0
}

// Apply writes the edits under root. Each file is rewritten through a
// temporary file in the same directory, keeping its mode, and only if
// every edited line still reads as planned.
func Apply(root string, edits []Edit) error {
	byFile := map[string][]Edit{}
	var order []string
	for _, e := range edits {
		if _, seen := byFile[e.Path]; !seen {
			order = append(order, e.Path)
		}
		byFile[e.Path] = append(byFile[e.Path], e)
	}
	for _, rel := range order {
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(full)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", rel)
		}
		data, err := os.ReadFile(full)
		if err != nil {
			return err
		}
		lines := bytes.Split(data, []byte("\n"))
		for _, e := range byFile[rel] {
			if e.Line < 1 || e.Line > len(lines) || string(lines[e.Line-1]) != e.Old {
				return fmt.Errorf("%s:%d changed since it was read; run fix again", rel, e.Line)
			}
			lines[e.Line-1] = []byte(e.New)
		}
		tmp, err := os.CreateTemp(filepath.Dir(full), ".p30check-fix-*")
		if err != nil {
			return err
		}
		if _, err := tmp.Write(bytes.Join(lines, []byte("\n"))); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return err
		}
		if err := tmp.Chmod(info.Mode().Perm()); err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
			return err
		}
		if err := tmp.Close(); err != nil {
			os.Remove(tmp.Name())
			return err
		}
		if err := os.Rename(tmp.Name(), full); err != nil {
			os.Remove(tmp.Name())
			return err
		}
	}
	return nil
}
