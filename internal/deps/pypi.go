package deps

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// PyDependency is one dependency declared by a Python manifest.
type PyDependency struct {
	Name string // normalised (PEP 503): lower case, runs of -_. as -
	Spec string // the version specifier, e.g. ">=16.0,<18" or "==16.1.1"
	Raw  string // the specifier as written (Poetry's "^16.1" stays "^16.1")
	Line int
	From string // "requirements", "pyproject", "poetry"
}

// NormalizePyName applies PEP 503 name normalisation.
func NormalizePyName(name string) string {
	return strings.ToLower(pyNameSep.ReplaceAllString(strings.TrimSpace(name), "-"))
}

var (
	pyNameSep  = regexp.MustCompile(`[-_.]+`)
	tomlQuoted = regexp.MustCompile(`"[^"]*"|'[^']*'`)
	// A requirement line: name, optional [extras], then the specifier
	// up to an environment marker (;) or comment.
	pyReqLine = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)\s*(\[[^\]]*\])?\s*([^;#]*)`)
)

// ParseRequirements reads a pip requirements file. Options (-r, -e, --index-url),
// URLs and VCS requirements are skipped.
func ParseRequirements(data []byte) []PyDependency {
	var out []PyDependency
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") || strings.Contains(line, "://") {
			continue
		}
		m := pyReqLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		spec := strings.TrimSpace(m[3])
		out = append(out, PyDependency{Name: NormalizePyName(m[1]), Spec: spec, Raw: spec, Line: i + 1, From: "requirements"})
	}
	return out
}

// ParsePyproject reads the PEP 621 [project] dependencies and
// optional-dependencies arrays, and Poetry's [tool.poetry.*dependencies]
// tables, from a pyproject.toml.
func ParsePyproject(data []byte) []PyDependency {
	var out []PyDependency
	table := ""
	inArray := false
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripTomlComment(raw))
		if line == "" {
			continue
		}
		if !inArray && strings.HasPrefix(line, "[") {
			table = strings.TrimSpace(strings.Trim(line, "[]"))
			continue
		}
		if inArray || table == "project" || table == "project.optional-dependencies" || strings.HasPrefix(table, "dependency-groups") {
			// Array entries: "stellar-sdk>=17", possibly several per line.
			if !inArray {
				key, value, ok := strings.Cut(line, "=")
				if !ok {
					continue
				}
				key = strings.TrimSpace(key)
				if table == "project" && key != "dependencies" {
					continue
				}
				line = strings.TrimSpace(value)
				if !strings.HasPrefix(line, "[") {
					continue
				}
				line = line[1:]
				inArray = true
			}
			if strings.Contains(tomlQuoted.ReplaceAllString(line, ""), "]") {
				inArray = false
			}
			for _, m := range tomlQuoted.FindAllString(line, -1) {
				str, _ := tomlString(m)
				if r := pyReqLine.FindStringSubmatch(str); r != nil {
					spec := strings.TrimSpace(r[3])
					out = append(out, PyDependency{Name: NormalizePyName(r[1]), Spec: spec, Raw: spec, Line: i + 1, From: "pyproject"})
				}
			}
			continue
		}
		if strings.HasPrefix(table, "tool.poetry") && strings.HasSuffix(table, "dependencies") {
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			d := PyDependency{Name: NormalizePyName(unquoteKey(strings.TrimSpace(key))), Line: i + 1, From: "poetry"}
			value = strings.TrimSpace(value)
			if s, ok := tomlString(value); ok {
				d.Spec, d.Raw = poetrySpec(s), s
			} else if strings.HasPrefix(value, "{") {
				f := inlineTable(value)
				if f["git"] != "" || f["path"] != "" || f["url"] != "" {
					d.Spec = "@other"
				} else {
					d.Spec, d.Raw = poetrySpec(f["version"]), f["version"]
				}
			}
			out = append(out, d)
		}
	}
	return out
}

// poetrySpec turns Poetry's "^16.1" and bare "16.1" (both caret ranges) into
// a PEP 440 lower bound; other forms pass through.
func poetrySpec(s string) string {
	s = strings.TrimSpace(s)
	switch {
	case strings.HasPrefix(s, "^"), strings.HasPrefix(s, "~") && !strings.HasPrefix(s, "~="):
		return ">=" + strings.TrimLeft(s, "^~")
	case s != "" && s[0] >= '0' && s[0] <= '9':
		return ">=" + s
	}
	return s
}

// ParsePipfileLock reads the "default" and "develop" sections of a
// Pipfile.lock.
func ParsePipfileLock(data []byte) ([]PyDependency, error) {
	var lock map[string]map[string]struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("not a Pipfile.lock: %w", err)
	}
	var out []PyDependency
	for _, section := range []string{"default", "develop"} {
		for name, p := range lock[section] {
			out = append(out, PyDependency{Name: NormalizePyName(name), Spec: p.Version, Line: keyLine(data, name), From: "Pipfile.lock"})
		}
	}
	return out, nil
}

// ResolvePySpec interprets a PEP 440 specifier. "==1.2.3" (and "===1.2.3")
// is exact; a lower bound (">=", "~=", "==1.2.*", or ">" taken as its own
// version) is a range judged at that version. Anything else is unresolved.
func ResolvePySpec(spec string) (Version, SpecKind) {
	spec = strings.TrimSpace(spec)
	if spec == "" || spec == "@other" || strings.HasPrefix(spec, "@") {
		return Version{}, SpecUnresolved
	}
	exact := ""
	lower := ""
	for _, c := range strings.Split(spec, ",") {
		c = strings.TrimSpace(c)
		switch {
		case strings.HasPrefix(c, "==="):
			exact = c[3:]
		case strings.HasPrefix(c, "==") && strings.HasSuffix(c, ".*"):
			lower = strings.TrimSuffix(c[2:], ".*")
		case strings.HasPrefix(c, "=="):
			exact = c[2:]
		case strings.HasPrefix(c, ">="), strings.HasPrefix(c, "~="):
			lower = c[2:]
		case strings.HasPrefix(c, ">") && !strings.HasPrefix(c, ">="):
			lower = c[1:]
		}
	}
	if exact != "" {
		if v, ok := ParseVersion(padVersion(pyToSemver(exact))); ok {
			return v, SpecExact
		}
		return Version{}, SpecUnresolved
	}
	if lower != "" {
		if v, ok := ParseVersion(padVersion(pyToSemver(lower))); ok {
			return v, SpecRange
		}
	}
	return Version{}, SpecUnresolved
}

// pyToSemver maps PEP 440 pre-releases ("17.0.0b0", "17.0.0rc1") onto
// semver pre-release form so they order before the release.
func pyToSemver(v string) string {
	v = strings.TrimSpace(v)
	for _, tag := range []string{"rc", "b", "a"} {
		if i := strings.Index(v, tag); i > 0 && v[i-1] >= '0' && v[i-1] <= '9' {
			return v[:i] + "-" + tag + "." + strings.TrimLeft(v[i+len(tag):], ".")
		}
	}
	return v
}
