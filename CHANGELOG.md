# Changelog

## Unreleased

### Changed
- The Action's default `version`, the README and docs/ci-integration.md now
  point at v0.2.0.

## v0.2.0 - 2026-12-29

Adds Rust and Soroban, Python and Java checks, `p30check fix`, a GitHub
Action, real Testnet ledger evidence, and a five-check merge gate.

### Added
- A composite GitHub Action (`action.yml`, #9): downloads the release
  archive for the runner, checks it against `SHA256SUMS`, runs the scan with
  `path`, `fail-on`, `format` and `version` inputs, and writes the report to
  the job summary. Tested on Linux, macOS and Windows runners.
- `p30check fix <path>`: prints the manifest edits that move each Stellar
  SDK to its first Protocol 30 release (go.mod, package.json, Cargo.toml,
  requirements, pyproject.toml, pom.xml, Gradle files and catalogs), and
  applies them with `--write`. Lockfiles are left to the package manager,
  and the output names the command for each. Upper bounds that exclude the
  fixed version, aliases, forks and package renames are listed, not edited.
- A five-check merge gate (docs/merge-gate.md): `malware-scan` (IOC and
  heuristic scan plus ClamAV), `lint` (gofmt, vet, tidy go.mod, staticcheck,
  govulncheck), `self-check` (repeatable reports, linear matchers, no high
  findings on its own source), a single `ci` result, and `auto-merge`, which
  merges only what a maintainer approved on its latest commit.
- Four real Testnet ledger headers from around the Protocol 30 upgrade
  (testdata/ledgers/testnet, evidence E27) and a test that reads them
  offline. go-stellar-sdk v0.7.3 and @stellar/stellar-sdk 16.3.1 fail to
  decode the ledgers after the upgrade; v0.8.0 and 17.3.0 decode them, as
  P30-DEP-001 assumes (docs/verification.md).
- P30-DEP-001 checks the Python SDK (`stellar-sdk` before 17.0.0) from
  `requirements*.txt`, `pyproject.toml` (PEP 621 and Poetry), `poetry.lock`,
  `uv.lock` and `Pipfile.lock`, and the Java SDK
  (`network.lightsail:stellar-sdk` before 6.0.0) from `pom.xml`,
  `build.gradle(.kts)` and Gradle version catalogs (evidence E28, E29).
- Rust source support for the three source rules. P30-ADDR-001 finds
  `Regex::new`/`regex!` address patterns, `starts_with` and `chars().next()`
  prefix checks, letter lists and `matches!`, and `match` arms on
  `ScAddress`/`Strkey` with no `MuxedContract`. P30-TS-001 finds division by
  `env.ledger().timestamp()` differences, the timestamp used as a storage
  key, and timestamp comparisons. P30-XDR-001 ties
  `LedgerHeader::from_xdr*` to `stellar-xdr` before 30.0.0 and flags
  `StellarValueExt` matches with no `SignedMs` arm. `#[cfg(test)]` items,
  `tests/` and `benches/` are skipped.
- P30-DEP-001 reads Rust manifests: `Cargo.toml` (all dependency tables,
  inline and dotted forms, renamed packages, workspace inheritance) and
  `Cargo.lock`. It checks `stellar-xdr` (30.0.0+), `stellar-strkey` (1.0.0+
  for `W` addresses), `soroban-sdk` and `soroban-env-host` (30.0.0+); see
  evidence rows E24–E26. `target/` is no longer scanned.
- Issue forms (bug, wrong or missing finding), a pull request checklist,
  Dependabot updates for workflow actions, and docs/maintaining.md (branch
  and tag rulesets, security settings, topics).
- docs/reading-reports.md: what severity, confidence, warnings and skipped
  entries mean, and what to do about each.
- docs/wave-submission.md: Drips Stellar Wave eligibility checklist,
  application steps, project description, demo and issue complexities.
- docs/maintaining.md: the daily maintenance procedure and its limits.

### Fixed
- The merge gate no longer uses `pull_request_target`, which GitHub now
  blocks by default in public repositories (every run failed to start). It
  first sees a new commit when `ci` is requested for it instead.
- Docs: the file-size ceiling in docs/architecture.md (16 MiB), the exact
  list of findings `--fail-on high` gates on in docs/ci-integration.md, and
  stale "dev" and "once released" wording.

### Changed
- SECURITY.md: fixes go into the latest release; older releases are not patched.

## v0.1.0 - 2026-10-27

First release. `p30check` is an offline, read-only scanner that flags Stellar
Protocol 30 compatibility risks in Go and JavaScript/TypeScript
repositories, with four rules: outdated SDK versions (P30-DEP-001), address
checks that reject CAP-84 `W` addresses (P30-ADDR-001), ledger decoding that
fails on CAP-88 ledgers (P30-XDR-001) and close-time assumptions
(P30-TS-001). Findings are static indications, not proof of breakage or of
compatibility; see
[limitations](https://github.com/Protocol-30/stellar-p30-check/blob/v0.1.0/docs/limitations.md)
and [rules](https://github.com/Protocol-30/stellar-p30-check/blob/v0.1.0/docs/rules.md).
Verify downloads against `SHA256SUMS`; see the
[CI guide](https://github.com/Protocol-30/stellar-p30-check/blob/v0.1.0/docs/ci-integration.md).

### Added
- Apache License 2.0 (`LICENSE`).
- Release tooling: `scripts/release-build.sh` builds reproducible archives
  for linux/darwin/windows on amd64/arm64 plus `SHA256SUMS`;
  `.github/workflows/release.yml` drafts a GitHub release on a `v*` tag; CI
  builds a snapshot of every target on each pull request.
- `p30check version` reports the module version for `go install` and VCS
  builds when no release version was linked in.
- docs/ci-integration.md and docs/release.md.
- Integration fixtures (`testdata/integration`), a malformed-input scan
  test, a whole-pipeline fuzzer (`FuzzCheckAll`), a self-scan test and
  docs/verification.md.
- P30-XDR-001: ledger decoding in projects whose resolved SDK has no
  Protocol 30 XDR, `StellarValueType` switches and comparisons without the
  CAP-88 `_MS` arms, single-arm `GetLcValueSignature` /
  `MustLcValueSignature`, and vendored `.x` files that predate CAP-88 or
  CAP-84. `.x` files are now discovered.
- P30-TS-001: division by, and comparison of, whole-second close times that
  CAP-88 allows to repeat between ledgers.
- P30-ADDR-001: finds address checks in Go and JS/TS that accept `C` with
  `G` or `M` but not CAP-84 `W` addresses (regexes, `StrKey`/`strkey`
  predicates, prefix checks and lists), and `SCAddress` / strkey version
  switches with no muxed-contract case. Go uses `go/parser`; JS/TS uses a
  tokenizer. New `source-unparsed` warning.
- P30-DEP-001: flags official Stellar SDK versions without Protocol 30
  support, read from `go.mod` (with `replace`), npm lockfiles (v1-v3,
  workspaces, aliases) and `package.json`. Capability table sourced from the
  published packages (docs/evidence.md E10-E14).
- Rules can return warnings; malformed manifests produce `manifest-unparsed`
  instead of failing the scan. New `rules-not-implemented` and
  `lockfile-not-parsed` warnings.
- docs/roadmap.md tracks progress by DripWave phase (replaces M0-M8 labels);
  docs/rules.md documents each rule.
- `p30check scan <path>` with `--format text|json`, `--fail-on none|high`,
  `--max-file-bytes`, `--max-files`, `--follow-symlinks`; `version` and
  `help` commands; exit codes 0/1/2.
- Root-bound file discovery for Go and JS/TS manifests, lockfiles and
  sources, with ignored directories, size/count/depth ceilings and symlink
  handling.
- Versioned report (`schema_version` "1") with text and JSON renderers,
  stable sorting and an injectable clock.
- Evidence log for CAP-84/87/88 and the official Go and JS SDKs.

### Fixed
- Six crafted inputs of 1 MB or less (deeply nested JS division, switches,
  comparisons and classes; Go functions with tens of thousands of
  comparisons or prefix checks) took over a minute to scan. The JS/TS
  matchers now use a precomputed bracket index and the Go scope checks are
  memoised; all six finish in under a second. Regression tests pin them.

### Changed
- Source rules run in one shared pass: each file is read and parsed once
  for all of them (about 2x faster on a 650-file Go tree), with identical
  results.
- Default `--max-file-bytes` raised from 2 MiB to 16 MiB so typical npm
  lockfiles are read.
