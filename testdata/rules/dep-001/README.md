# P30-DEP-001 fixtures

Each directory is a minimal project for the SDK version check. Package
names and versions are real published releases (see `docs/evidence.md`
rows E10-E14, E24-E26, E28 and E29); the projects themselves are invented and contain no ledger
data. Expected results are in `internal/rules/dep_test.go`.

| Directory | Case | Expected |
|-----------|------|----------|
| go-legacy | go-stellar-sdk v0.7.3 | high severity, high confidence |
| go-deprecated | deprecated github.com/stellar/go | high, high |
| go-modern | go-stellar-sdk v0.8.0 | no finding |
| go-replaced | v0.7.3 replaced by a local fork | info, low (cannot verify) |
| js-range-old | `^16.0.0`, no lockfile | high, low (range only) |
| js-locked-old | `^16.0.0`, lockfile installs 16.3.1 | high, high on the lockfile |
| js-xdr-only | exact 16.4.0 | medium, high (no `W` support) |
| js-modern | `^17.3.0`, lockfile installs 17.4.0 | no finding |
| js-yarn | `~17.2.0` with yarn.lock (not parsed) | high, low + lockfile-not-parsed warning |
| js-workspace | npm workspace; root lock installs 17.3.0 for `web`, stellar-base 15.0.0 at root | high, high for stellar-base only |
| js-unresolved | git URL and `npm:...@latest` alias | info, low for each |
| malformed | truncated package.json and go.mod | manifest-unparsed warnings, no findings |
| rust-contract-old | soroban-sdk 29.0.1 in Cargo.lock, with its own stellar-xdr 28.0.0 | medium, high on the soroban-sdk entry only |
| rust-contract-modern | soroban-sdk 30.1.0 in Cargo.lock | no finding |
| rust-tool-old | `stellar-xdr = { version = "28.0.1" }`, `stellar-strkey = "=0.0.16"`, no lockfile | high, low; medium, high |
| rust-workspace | `soroban-sdk = "29"` in `[workspace.dependencies]`, member uses `workspace = true` | medium, low on the root only |
| rust-git | `[dependencies.soroban-sdk]` from git | info, low |
| py-requirements | `stellar_sdk==16.1.1` with a marker | high, high |
| py-pyproject | `stellar-sdk[aiohttp]>=16.0,<18` in a multi-line PEP 621 array | high, low |
| py-poetry-locked | Poetry `^16.1`, `poetry.lock` locks 16.1.1 | high, high on the lockfile only |
| py-modern | `stellar-sdk==17.1.0` | no finding |
| java-maven | `${stellar.version}` = 5.0.0 | high, high |
| java-gradle | `"network.lightsail:stellar-sdk:4.0.1"`, a commented-out line, and `6.+` | high, high; info, low |
| java-catalog | `version.ref` to 5.0.0 | high, high |
| java-modern | `'network.lightsail:stellar-sdk:6.1.0'` | no finding |
