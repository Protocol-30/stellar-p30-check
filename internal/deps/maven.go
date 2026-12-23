package deps

import (
	"regexp"
	"strings"
)

// JavaDependency is one Maven coordinate declared by a pom.xml, a Gradle
// build file or a Gradle version catalog.
type JavaDependency struct {
	Coord string // "group:artifact"
	Spec  string // the version, with a pom ${property} or catalog version.ref resolved; "" when none is given
	Raw   string // the pom version as written, such as "${stellar.version}"
	Ref   string // the catalog version.ref key, if any
	Line  int
	From  string // "pom.xml", "gradle", "version catalog"
}

var (
	pomDep = regexp.MustCompile(`(?s)<dependency>(.*?)</dependency>`)
	pomTag = func(tag string) *regexp.Regexp {
		return regexp.MustCompile(`<` + tag + `>\s*([^<]*?)\s*</` + tag + `>`)
	}
	pomGroup    = pomTag("groupId")
	pomArtifact = pomTag("artifactId")
	pomVersion  = pomTag("version")
	pomProps    = regexp.MustCompile(`(?s)<properties>(.*?)</properties>`)
	pomProp     = regexp.MustCompile(`<([A-Za-z0-9_.-]+)>\s*([^<]*?)\s*</[A-Za-z0-9_.-]+>`)
	// implementation 'g:a:v', api("g:a:v"), testImplementation group: 'g', name: 'a', version: 'v'
	gradleCoord = regexp.MustCompile(`["']([A-Za-z0-9_.-]+):([A-Za-z0-9_.-]+):([^"'@:]+)["']`)
	gradleNamed = regexp.MustCompile(`group\s*[:=]\s*["']([^"']+)["']\s*,\s*name\s*[:=]\s*["']([^"']+)["']\s*,\s*version\s*[:=]\s*["']([^"']+)["']`)
)

// ParsePom reads <dependency> entries of a pom.xml, resolving
// ${property} versions from the same file's <properties>.
func ParsePom(data []byte) []JavaDependency {
	s := string(data)
	props := map[string]string{}
	for _, block := range pomProps.FindAllStringSubmatch(s, -1) {
		for _, m := range pomProp.FindAllStringSubmatch(block[1], -1) {
			props[m[1]] = m[2]
		}
	}
	var out []JavaDependency
	for _, loc := range pomDep.FindAllStringSubmatchIndex(s, -1) {
		body := s[loc[2]:loc[3]]
		g, a := pomGroup.FindStringSubmatch(body), pomArtifact.FindStringSubmatch(body)
		if g == nil || a == nil {
			continue
		}
		d := JavaDependency{Coord: g[1] + ":" + a[1], Line: 1 + strings.Count(s[:loc[0]], "\n"), From: "pom.xml"}
		if v := pomVersion.FindStringSubmatch(body); v != nil {
			d.Spec, d.Raw = v[1], v[1]
			if strings.HasPrefix(d.Spec, "${") && strings.HasSuffix(d.Spec, "}") {
				if p, ok := props[d.Spec[2:len(d.Spec)-1]]; ok {
					d.Spec = p
				}
			}
		}
		out = append(out, d)
	}
	return out
}

// ParseGradle reads "group:artifact:version" strings and
// group/name/version maps from build.gradle and build.gradle.kts.
func ParseGradle(data []byte) []JavaDependency {
	var out []JavaDependency
	for i, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "//") {
			continue
		}
		for _, m := range gradleCoord.FindAllStringSubmatch(line, -1) {
			out = append(out, JavaDependency{Coord: m[1] + ":" + m[2], Spec: m[3], Line: i + 1, From: "gradle"})
		}
		for _, m := range gradleNamed.FindAllStringSubmatch(line, -1) {
			out = append(out, JavaDependency{Coord: m[1] + ":" + m[2], Spec: m[3], Line: i + 1, From: "gradle"})
		}
	}
	return out
}

// ParseVersionCatalog reads the [libraries] of a Gradle version catalog
// (gradle/libs.versions.toml): `x = "g:a:v"`, `x = { module = "g:a", version = "v" }`,
// `x = { group = "g", name = "a", version.ref = "k" }`.
func ParseVersionCatalog(data []byte) []JavaDependency {
	versions := map[string]string{}
	table := ""
	type pending struct {
		coord, ref string
		d          JavaDependency
	}
	var libs []pending
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(stripTomlComment(raw))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			table = strings.Trim(line, "[] ")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch table {
		case "versions":
			if s, ok := tomlString(value); ok {
				versions[unquoteKey(key)] = s
			}
		case "libraries":
			p := pending{d: JavaDependency{Line: i + 1, From: "version catalog"}}
			if s, ok := tomlString(value); ok {
				parts := strings.Split(s, ":")
				if len(parts) == 3 {
					p.d.Coord, p.d.Spec = parts[0]+":"+parts[1], parts[2]
				}
			} else {
				f := inlineTable(value)
				switch {
				case f["module"] != "":
					p.d.Coord = f["module"]
				case f["group"] != "" && f["name"] != "":
					p.d.Coord = f["group"] + ":" + f["name"]
				}
				p.d.Spec = f["version"]
				p.ref = f["version.ref"]
			}
			if p.d.Coord != "" {
				libs = append(libs, p)
			}
		}
	}
	var out []JavaDependency
	for _, p := range libs {
		if p.ref != "" {
			p.d.Spec, p.d.Ref = versions[p.ref], p.ref
		}
		out = append(out, p.d)
	}
	return out
}

// ResolveJavaSpec interprets a Maven or Gradle version. A plain version is
// exact (Maven treats it as the version to use); "x.+", "latest.*" and
// ranges such as "[5.0,)" are unresolved.
func ResolveJavaSpec(spec string) (Version, SpecKind) {
	spec = strings.TrimSpace(spec)
	if spec == "" || strings.ContainsAny(spec, "[]()+,$") || strings.HasPrefix(spec, "latest") {
		return Version{}, SpecUnresolved
	}
	v, ok := ParseVersion(padVersion(spec))
	if !ok {
		return Version{}, SpecUnresolved
	}
	return v, SpecExact
}
