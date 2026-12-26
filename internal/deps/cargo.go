package deps

import (
	"fmt"
	"strings"
)

// CargoDependency is one dependency declared in a Cargo.toml, in any
// [dependencies]-style table.
type CargoDependency struct {
	Name  string // the crate name; a renamed dependency's `package` value
	Key   string // the key as written in the manifest
	Spec  string // the version requirement; "" when none is given
	Table string // the table it was declared in, e.g. "dependencies"
	Line  int
	Other string // "git", "path" or "workspace" when the crate does not come from crates.io by version
}

// CargoPackage is one [[package]] entry of a Cargo.lock.
type CargoPackage struct {
	Name, Version string
	Line          int
	Registry      bool     // source is a registry, not git or a local path
	Local         bool     // no source: a workspace member or path crate
	Deps          []string // names of the packages it depends on
}

// ParseCargoToml reads the dependency tables of a Cargo.toml. It understands
// the TOML that manifests use in practice: `name = "req"`, inline tables
// `name = { version = "req", ... }` (on one line), and dotted tables
// `[dependencies.name]` with a `version` key. Anything else is ignored, not
// guessed at.
func ParseCargoToml(data []byte) ([]CargoDependency, error) {
	var out []CargoDependency
	table := ""
	var dotted *CargoDependency // open [dependencies.name] table
	flush := func() {
		if dotted != nil {
			out = append(out, *dotted)
			dotted = nil
		}
	}
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripTomlComment(raw))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			flush()
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("line %d: unterminated table header", i+1)
			}
			header := strings.TrimSpace(strings.Trim(line, "[]"))
			table = ""
			if t, name, ok := dottedDepTable(header); ok {
				dotted = &CargoDependency{Name: name, Key: name, Table: t, Line: i + 1}
				continue
			}
			if isDepTable(header) {
				table = header
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = unquoteKey(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if dotted != nil {
			switch key {
			case "version":
				dotted.Spec, _ = tomlString(value)
			case "package":
				if s, ok := tomlString(value); ok {
					dotted.Name = s
				}
			case "git", "path":
				dotted.Other = key
			case "workspace":
				if value == "true" {
					dotted.Other = "workspace"
				}
			}
			continue
		}
		if table == "" || strings.Contains(key, ".") {
			if table != "" && strings.HasSuffix(key, ".workspace") && value == "true" {
				name := strings.TrimSuffix(key, ".workspace")
				out = append(out, CargoDependency{Name: name, Key: name, Table: table, Line: i + 1, Other: "workspace"})
			}
			continue
		}
		d := CargoDependency{Name: key, Key: key, Table: table, Line: i + 1}
		if s, ok := tomlString(value); ok {
			d.Spec = s
		} else if strings.HasPrefix(value, "{") {
			fields := inlineTable(value)
			d.Spec = fields["version"]
			if p := fields["package"]; p != "" {
				d.Name = p
			}
			for _, k := range []string{"git", "path"} {
				if _, ok := fields[k]; ok {
					d.Other = k
				}
			}
			if fields["workspace"] == "true" {
				d.Other = "workspace"
			}
		} else {
			continue
		}
		out = append(out, d)
	}
	flush()
	return out, nil
}

// ParseCargoLock reads the [[package]] entries of a Cargo.lock.
func ParseCargoLock(data []byte) ([]CargoPackage, error) {
	var out []CargoPackage
	var cur *CargoPackage
	sawPackage := false
	flush := func() {
		if cur != nil && cur.Name != "" && cur.Version != "" {
			out = append(out, *cur)
		}
		cur = nil
	}
	inDeps := false
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripTomlComment(raw))
		if line == "" {
			continue
		}
		if inDeps {
			inDeps = !strings.HasPrefix(line, "]")
			if cur != nil {
				cur.Deps = append(cur.Deps, lockDepNames(line)...)
			}
			continue
		}
		if strings.HasPrefix(line, "[") {
			flush()
			if line == "[[package]]" {
				sawPackage = true
				cur = &CargoPackage{Line: i + 1, Local: true}
			}
			continue
		}
		if cur == nil {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if key == "dependencies" {
			cur.Deps = append(cur.Deps, lockDepNames(value)...)
			inDeps = strings.HasPrefix(value, "[") && !strings.HasSuffix(value, "]")
			continue
		}
		s, ok := tomlString(value)
		if !ok {
			continue
		}
		switch key {
		case "name":
			cur.Name = s
		case "version":
			cur.Version = s
		case "source":
			cur.Local = false
			cur.Registry = strings.HasPrefix(s, "registry+") || strings.HasPrefix(s, "sparse+")
		}
	}
	flush()
	if !sawPackage {
		return nil, fmt.Errorf("no [[package]] entries")
	}
	return out, nil
}

// ResolveCargoReq interprets a Cargo version requirement. "=1.2.3" is an
// exact pin. A bare or caret requirement ("1.2", "^1.2.3"), a tilde
// requirement or a ">=" lower bound is a range, and the returned version is
// the lowest one it allows. Anything else (wildcards, upper bounds only,
// several comparators that do not start with a lower bound) is unresolved.
func ResolveCargoReq(req string) (Version, SpecKind) {
	req = strings.TrimSpace(req)
	if req == "" || strings.Contains(req, "*") {
		return Version{}, SpecUnresolved
	}
	first, _, _ := strings.Cut(req, ",")
	first = strings.TrimSpace(first)
	kind := SpecRange
	switch {
	case strings.HasPrefix(first, "="):
		first, kind = first[1:], SpecExact
		if strings.Contains(req, ",") {
			return Version{}, SpecUnresolved
		}
	case strings.HasPrefix(first, ">="):
		first = first[2:]
	case strings.HasPrefix(first, "^"), strings.HasPrefix(first, "~"):
		first = first[1:]
	case strings.HasPrefix(first, "<"), strings.HasPrefix(first, ">"):
		return Version{}, SpecUnresolved
	}
	v, ok := ParseVersion(padVersion(strings.TrimSpace(first)))
	if !ok {
		return Version{}, SpecUnresolved
	}
	return v, kind
}

// padVersion turns "30" and "30.1" into "30.0.0" and "30.1.0"; the
// pre-release part, if any, is kept.
func padVersion(s string) string {
	core, pre, hasPre := strings.Cut(s, "-")
	n := strings.Count(core, ".")
	for ; n < 2; n++ {
		core += ".0"
	}
	if hasPre {
		return core + "-" + pre
	}
	return core
}

var cargoDepTables = []string{"dependencies", "dev-dependencies", "build-dependencies"}

func isDepTable(header string) bool {
	if header == "workspace.dependencies" {
		return true
	}
	for _, t := range cargoDepTables {
		if header == t || (strings.HasPrefix(header, "target.") && strings.HasSuffix(header, "."+t)) {
			return true
		}
	}
	return false
}

// dottedDepTable recognises "dependencies.name" and its variants.
func dottedDepTable(header string) (table, name string, ok bool) {
	for _, t := range append([]string{"workspace.dependencies"}, cargoDepTables...) {
		if rest, found := strings.CutPrefix(header, t+"."); found {
			if strings.Contains(rest, ".") && !strings.HasPrefix(rest, "\"") {
				return "", "", false
			}
			return t, unquoteKey(rest), true
		}
	}
	return "", "", false
}

func stripTomlComment(s string) string {
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			if c == '\\' && inStr == '"' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'':
			inStr = c
		case c == '#':
			return s[:i]
		}
	}
	return s
}

func unquoteKey(k string) string {
	if s, ok := tomlString(k); ok {
		return s
	}
	return k
}

// tomlString returns the contents of a basic or literal TOML string.
func tomlString(v string) (string, bool) {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1], true
	}
	return "", false
}

// inlineTable splits `{ a = "x", b = true }` into its top-level keys. Nested
// arrays and tables are skipped as values.
func inlineTable(v string) map[string]string {
	out := map[string]string{}
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "{") || !strings.HasSuffix(v, "}") {
		return out
	}
	v = v[1 : len(v)-1]
	depth, inStr, start := 0, byte(0), 0
	parts := []string{}
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case inStr != 0:
			if c == '\\' && inStr == '"' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'':
			inStr = c
		case c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			depth--
		case c == ',' && depth == 0:
			parts = append(parts, v[start:i])
			start = i + 1
		}
	}
	parts = append(parts, v[start:])
	for _, p := range parts {
		k, val, ok := strings.Cut(p, "=")
		if !ok {
			continue
		}
		k = unquoteKey(strings.TrimSpace(k))
		val = strings.TrimSpace(val)
		if s, ok := tomlString(val); ok {
			out[k] = s
		} else {
			out[k] = val
		}
	}
	return out
}

// lockDepNames pulls the package names out of a piece of a Cargo.lock
// dependencies array: `"soroban-sdk"`, `"stellar-xdr 28.0.1"` or
// `"stellar-xdr 30.0.0 (registry+https://...)"`.
func lockDepNames(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.Trim(strings.TrimSpace(part), "[]")
		str, ok := tomlString(strings.TrimSpace(part))
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(str, " ")
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// DirectLockDeps returns the names that some local package (a workspace
// member) of the lockfile depends on directly.
func DirectLockDeps(pkgs []CargoPackage) map[string]bool {
	out := map[string]bool{}
	for _, p := range pkgs {
		if p.Local {
			for _, d := range p.Deps {
				out[d] = true
			}
		}
	}
	return out
}
