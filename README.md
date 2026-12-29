# stellar-p30-check

An offline, read-only command-line scanner that flags Stellar
**Protocol 30** compatibility risks in Go, JavaScript/TypeScript, Rust
(Soroban), Python and Java repositories: outdated SDKs, address validation that rejects CAP-84 `W`
muxed-contract addresses, and ledger-header decoding that predates CAP-88.

> **Status: v0.2.0 released; DripWave Phases 1–11 done.**
> All four planned rules ship:
> [P30-DEP-001](docs/rules.md#p30-dep-001-stellar-sdk-version) (SDK versions),
> [P30-ADDR-001](docs/rules.md#p30-addr-001-w-address-handling) (address
> checks that reject `W`), [P30-XDR-001](docs/rules.md#p30-xdr-001-ledger-xdr)
> (ledger decoding that fails on CAP-88 ledgers) and
> [P30-TS-001](docs/rules.md#p30-ts-001-close-times) (close-time
> assumptions). Verification results: [docs/verification.md](docs/verification.md).
> Latest release: [v0.1.0](https://github.com/Protocol-30/stellar-p30-check/releases/tag/v0.1.0)
> (binaries for Linux, macOS and Windows, with `SHA256SUMS`). It scans Go and
> JavaScript/TypeScript only. Rust, Python and Java support, `p30check fix` and
> the GitHub Action are on `main` and not in a release yet: build from source to
> use the scanner features. See [docs/roadmap.md](docs/roadmap.md) and
> Latest release: [v0.2.0](https://github.com/Protocol-30/stellar-p30-check/releases/tag/v0.2.0)
> (binaries for Linux, macOS and Windows, with `SHA256SUMS`). See [docs/roadmap.md](docs/roadmap.md) and
> [docs/limitations.md](docs/limitations.md).

## Quick start

Download a binary from the
[v0.2.0 release](https://github.com/Protocol-30/stellar-p30-check/releases/tag/v0.2.0)
and check it against `SHA256SUMS` (steps in
[docs/ci-integration.md](docs/ci-integration.md)), or install with Go 1.25 or
newer:

```sh
go install github.com/Protocol-30/stellar-p30-check/cmd/p30check@v0.2.0
```

To build from source (CI tests on Go 1.26 and 1.27):

```sh
go build -o p30check ./cmd/p30check
./p30check scan path/to/your/repo
./p30check scan path/to/your/repo --format json
```

Example, on a fixture that pins `@stellar/stellar-sdk` 16.4.0:

```text
$ ./p30check scan testdata/fixtures/js-app
p30check 0.2.0 - Stellar Protocol 30 compatibility scan (report schema 1)
Target:     testdata/fixtures/js-app
...
Rules run:  4

Findings (1): 0 high, 1 medium, 0 info
  [medium severity, high confidence] P30-DEP-001 package.json:5
      @stellar/stellar-sdk 16.4.0: decodes Protocol 30 ledgers but cannot handle W muxed-contract addresses (CAP-84)
      evidence: package.json dependencies declares "@stellar/stellar-sdk": "16.4.0"
      fix:      Upgrade to @stellar/stellar-sdk 17.3.0 or later. Stay on 16.4.x only if the app never parses, validates or displays contract addresses.
...
```

Full outputs: [testdata/golden/](testdata/golden/).

## What it checks today

| SDK | Flagged |
|-----|---------|
| `github.com/stellar/go-stellar-sdk` | before v0.8.0 |
| `github.com/stellar/go` | always (deprecated, no Protocol 30 support) |
| `@stellar/stellar-sdk` | before 17.3.0 (16.4.x is medium: ledgers decode, `W` addresses do not) |
| `@stellar/stellar-base`, `stellar-sdk`, `stellar-base` | published versions have no Protocol 30 support |
| `soroban-sdk`, `soroban-env-host` (Rust) | before 30.0.0 (medium: tests and simulation follow pre-Protocol 30 rules) |
| `stellar-xdr` (Rust) | before 30.0.0 |
| `stellar-strkey` (Rust) | before 1.0.0 (medium: no `W` addresses) |
| `stellar-sdk` (Python) | before 17.0.0 |
| `network.lightsail:stellar-sdk` (Java) | before 6.0.0 |

Versions are read from `go.mod`, `package-lock.json` / `npm-shrinkwrap.json`,
`package.json`, `Cargo.lock`, `Cargo.toml`, `requirements*.txt`,
`pyproject.toml`, `poetry.lock`, `uv.lock`, `Pipfile.lock`, `pom.xml`,
`build.gradle(.kts)` and `gradle/libs.versions.toml`.

It also reads Go, JS/TS and Rust source for address checks that accept contract
(`C`) and muxed (`M`) addresses but not `W`: regexes such as
`/^[GMC][A-Z2-7]{55}$/`, combined `StrKey.isValid*` calls, prefix checks,
and `SCAddress` type switches with no muxed-contract case.

It flags ledger decoding (`xdr.LedgerCloseMeta`, `LedgerHeader.fromXDR`,
`getLedgers()`) in projects whose SDK cannot decode Protocol 30 ledgers,
`StellarValue` switches without the CAP-88 `_MS` arms, single-arm signature
accessors, vendored `.x` files that predate Protocol 30, and division by a
difference of whole-second close times.

Details and known false positives: [docs/rules.md](docs/rules.md).

What a report means and what to do about each finding: [docs/reading-reports.md](docs/reading-reports.md).

Using it in CI (GitHub Actions, GitLab): [docs/ci-integration.md](docs/ci-integration.md).

## Fixing what it finds

`p30check fix <path>` shows the version edits that would move each Stellar
SDK in your manifests to its first Protocol 30 release, and `--write`
applies them. It is newer than v0.1.0, so build from source for now:

```
$ p30check fix .
p30check fix: 1 edit(s) in 1 file(s) (dry run; add --write to apply)

go.mod:5  github.com/stellar/go-stellar-sdk v0.7.3 -> v0.8.0
  - require github.com/stellar/go-stellar-sdk v0.7.3
  + require github.com/stellar/go-stellar-sdk v0.8.0

Then run:
  - go mod tidy (in .)
```

It edits only the version text in `go.mod`, `package.json`, `Cargo.toml`,
`requirements*.txt`, `pyproject.toml`, `pom.xml`, `build.gradle(.kts)` and
`gradle/libs.versions.toml`. It never touches lockfiles or runs a package
manager; it prints the command that refreshes each one. Anything it cannot
change safely (an upper bound below the fixed version, an alias, a fork, a
package that must be replaced) is listed under "Not changed". Source
findings are not edited.

## Usage

```text
p30check scan <path> [flags]
  --format text|json        output format (default text)
  --fail-on none|high       exit 1 when a high-severity, high-confidence finding is reported (default none)
  --max-file-bytes N        skip files larger than N bytes (default 16777216)
  --max-files N             fail if more than N relevant files are found (default 20000)
  --follow-symlinks         include symlinked files whose target stays inside <path>
p30check fix <path> [--write]
  prints the manifest edits; --write applies them (not in v0.1.0)
p30check version
p30check help
```

Flags may come before or after the path.

| Exit code | Meaning |
|-----------|---------|
| 0 | Scan completed, nothing matched `--fail-on` |
| 1 | Scan completed, `--fail-on high` and a finding is high severity **and** high confidence |
| 2 | Usage error or the scan could not complete (no partial report is printed) |

## Safety

- `scan` reads files only; `fix` changes manifests only with `--write`.
  Neither ever executes, builds or imports scanned code, runs a package
  manager or uses the network.
- Stays inside `<path>`: symlinks are not followed by default, and never
  outside the root.
- Bounded by file-size, file-count, entry-count and depth ceilings, and
  every matcher runs in linear time, so crafted files cannot stall a CI job
  (see [docs/verification.md](docs/verification.md)).
- A malformed manifest produces a warning, not a crash.
- Reports use root-relative paths; text output escapes control characters.

## Documentation

- [docs/roadmap.md](docs/roadmap.md) — where the project is, by DripWave phase
- [docs/rules.md](docs/rules.md) — rule catalog
- [docs/reading-reports.md](docs/reading-reports.md) — reading a report and triaging findings
- [docs/architecture.md](docs/architecture.md) — pipeline, report schema, exit codes
- [docs/limitations.md](docs/limitations.md) — what a scan can and cannot tell you
- [docs/evidence.md](docs/evidence.md) — verified Protocol 30 / SDK facts with sources and dates
- [docs/verification.md](docs/verification.md) — what was tested, on what, and the results
- [docs/ci-integration.md](docs/ci-integration.md) — installing and gating in CI
- [docs/release.md](docs/release.md) — how releases are built and published
- [docs/maintaining.md](docs/maintaining.md) — repository settings, issues, labels and the daily maintenance run
- [docs/wave-submission.md](docs/wave-submission.md) — Drips Stellar Wave application brief
- [docs/plan/](docs/plan/) — original build plan and backlog
- [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), [CHANGELOG.md](CHANGELOG.md)

## License

Apache License 2.0; see [LICENSE](LICENSE). This is the license the
official Stellar Go and JS SDKs and stellar-xdr use.
