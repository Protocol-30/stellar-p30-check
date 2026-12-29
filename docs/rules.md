# Rules

| ID | Checks | Status |
|----|--------|--------|
| [P30-DEP-001](#p30-dep-001-stellar-sdk-version) | Stellar SDK versions in Go, npm, Rust, Python and Java manifests | Shipped (Phase 8.2) |
| [P30-ADDR-001](#p30-addr-001-w-address-handling) | Address handling that rejects CAP-84 `W` addresses | Shipped (Phase 8.3) |
| [P30-XDR-001](#p30-xdr-001-ledger-xdr) | Ledger decoding that will fail on CAP-88 ledgers | Shipped (Phase 8.4) |
| [P30-TS-001](#p30-ts-001-close-times) | Code that assumes whole-second close times differ between ledgers | Shipped (Phase 8.4) |

## P30-DEP-001: Stellar SDK version

Compares the official Stellar SDK versions a project uses with a capability
table built from the published packages ([evidence.md](evidence.md), rows
E10–E14, E24–E26, E28 and E29). Two capabilities matter for Protocol 30:

- **Ledger XDR** (CAP-88): after the upgrade every ledger header uses a new
  `StellarValue` arm. Libraries without it fail to decode those headers.
- **`W` addresses** (CAP-84): the new muxed-contract strkey.

### Packages and thresholds

| Package | No support | Ledger XDR only | Both |
|---------|-----------|-----------------|------|
| `github.com/stellar/go-stellar-sdk` | before v0.8.0 | — | v0.8.0+ |
| `github.com/stellar/go` (deprecated) | every version | — | — |
| `@stellar/stellar-sdk` | before 16.4.0; 17.0.0–17.2.x | 16.4.x | 17.3.0+ |
| `@stellar/stellar-base` | up to 15.0.0 (latest) | — | — |
| `stellar-sdk`, `stellar-base` (deprecated unscoped) | up to 13.3.0 / 13.1.0 (latest) | — | — |
| `stellar-xdr` (Rust) | before 30.0.0 | — | 30.0.0+ |
| `stellar-strkey` (Rust) | before 1.0.0 (no `W`) | n/a | 1.0.0+ |
| `soroban-sdk`, `soroban-env-host` (Rust) | before 30.0.0 | — | 30.0.0+ |
| `stellar-sdk` (Python, PyPI) | before 17.0.0 | — | 17.0.0+ |
| `network.lightsail:stellar-sdk` (Java, Maven) | before 6.0.0 | — | 6.0.0+ |

The Rust boundaries are rows E24–E26 of [evidence.md](evidence.md), and the Python and Java ones E28 and E29.

### Where versions come from

| Source | Confidence |
|--------|-----------|
| `go.mod` `require` (after applying `replace`) | high |
| `package-lock.json` / `npm-shrinkwrap.json` (lockfileVersion 1–3, workspaces, `npm:` aliases) | high |
| `package.json` exact pin such as `"16.4.0"` | high |
| `package.json` range such as `^16.0.0`, `~17.2.0`, `>=16.0.0`, `17.x` — judged at the **lowest** version it allows | low |
| `Cargo.lock` package that a workspace member depends on directly | high |
| `Cargo.toml` exact requirement such as `"=30.0.0"` | high |
| `Cargo.toml` requirement such as `"29"`, `"29.0.1"`, `"^29"`, `"~29.0"`, `">=29"` (Cargo reads a bare version as `^`) — judged at the lowest version it allows | low |
| `poetry.lock`, `uv.lock`, `Pipfile.lock` | high |
| `requirements*.txt` or `pyproject.toml` (PEP 621 or Poetry) pin `==16.1.1` | high |
| the same with a lower bound: `>=16.0,<18`, `~=17.0`, `==17.*`, Poetry `^16.1` — judged at that bound | low |
| `pom.xml` `<version>` (including a `${property}` from the same file), `build.gradle`/`build.gradle.kts` `"group:artifact:version"`, `gradle/libs.versions.toml` (`version` or `version.ref`) | high |
| Maven ranges, Gradle `6.+` and `latest.*`, a version from another file | info, low (unresolved) |

A `package.json` entry is skipped when an npm lockfile in the same folder or
any parent folder records that package (the lockfile finding covers it).
`yarn.lock` and `pnpm-lock.yaml` are not read yet; the rule says so with a
`lockfile-not-parsed` warning and falls back to the range.

For Rust, a `Cargo.toml` entry is skipped when a `Cargo.lock` in the same
folder or a parent folder records the crate, and a member's
`{ workspace = true }` entry is judged through the root's
`[workspace.dependencies]`. From a `Cargo.lock` only crates that a workspace
member uses directly are reported: `soroban-sdk` pins its own `stellar-xdr`,
and that copy is part of the `soroban-sdk` finding. `target/` is not scanned.

### Severity

| Situation | Severity |
|-----------|----------|
| No Protocol 30 support | high |
| Ledger XDR only (`@stellar/stellar-sdk` 16.4.x), or a strkey crate without `W` (`stellar-strkey` before 1.0.0) | medium |
| A Soroban contract SDK or host before 30.0.0: tests and simulation follow pre-Protocol 30 rules, but nothing decodes ledgers | medium |
| Pre-release below the threshold, version newer than the last known release of a frozen package, fork/local `replace`, git/URL/tag spec | info, low confidence |

`--fail-on high` therefore fails a build only for an exact, resolved version
with no Protocol 30 support.

### Examples

Flagged (high, high):

```text
require github.com/stellar/go-stellar-sdk v0.7.3
```

Flagged (medium, high):

```json
"dependencies": { "@stellar/stellar-sdk": "16.4.0" }
```

Not flagged:

```json
"dependencies": { "@stellar/stellar-sdk": "^17.3.0" }
```

All cases: [testdata/rules/dep-001](../testdata/rules/dep-001/README.md).

### Fix

- Go: `go get github.com/stellar/go-stellar-sdk@v0.8.0` (needs Go 1.25.0+).
  Code still on `github.com/stellar/go` must move to the new module path.
- JS: `npm install @stellar/stellar-sdk@^17.3.0`. Drop direct
  `@stellar/stellar-base` dependencies; the SDK bundles it.
- Upgrading the SDK does not change your own address validation. Code that
  checks prefixes (`G`, `M`, `C`) needs `W` too; that is P30-ADDR-001's job.

### Known false positives and negatives

- **False positive:** a range such as `^16.0.0` is judged at 16.0.0 even if
  your yarn/pnpm lockfile installs 16.4.1. Confidence is low for that reason ([#6](https://github.com/Protocol-30/stellar-p30-check/issues/6)).
- **False positive:** an app that only builds and submits transactions and
  never decodes ledger headers or contract addresses may keep working on an
  old SDK. The rule cannot see how the SDK is used.
- **False negative:** SDK copies under `vendor/` or `node_modules/`, bundled
  builds, and git-sourced forks are not version-checked.
- **False negative:** in an npm workspace, one root lockfile entry for a
  package counts for every `package.json` below it.

## P30-ADDR-001: `W` address handling

CAP-84 adds muxed contract addresses. Their strkey starts with `W` and is 69
characters long (SEP-23, [evidence.md](evidence.md) E15). Upgrading the SDK
does not change an application's own validation, so this rule looks for
address checks in Go, JavaScript, TypeScript and Rust source that leave `W` out.

### What it recognises

| Shape | Go | JS / TS | Rust |
|-------|----|---------|------|
| Address regex: `^` + prefix class + strkey body class | `regexp.MustCompile` / `Compile` / `MatchString` with a literal | regex literals, `RegExp("...")` | `Regex::new`, `RegexBuilder::new`, `RegexSet::new`, `regex!` with a (raw) string literal |
| SDK checks combined in one expression | `strkey.IsValid*` from go-stellar-sdk (or the old `github.com/stellar/go`) | `StrKey.isValid*` | — |
| Prefix checks on one value | `strings.HasPrefix(s, "G")`, `s[0] == 'G'`, `s[:1] == "G"` | `s.startsWith("G")`, `s[0] === "G"`, `s.charAt(0) === "G"` | `s.starts_with('G')`, `s.chars().next() == Some('G')`, `s.as_bytes()[0] == b'G'` |
| Prefix lists | `[]string{"G","C"}`, `[]byte{...}`, map keys, `strings.ContainsRune("GMC", ...)` | `["G","M","C"]`, `"GMC".includes(...)` | `['G', 'M', 'C']`, `"GMC".contains(...)`, `matches!(c, 'G' \| 'C')` |
| Address type switches | `switch` with `xdr.ScAddressTypeScAddressTypeContract` or `strkey.VersionByteContract` cases | `switch` mentioning `scAddressTypeContract` | `match` with a `ScAddress::Contract`, `ScAddressType::Contract` or `Strkey::Contract` arm |

Rust is read with a tokenizer like JS: raw strings, byte and char literals,
lifetimes and nested comments are handled, and items marked `#[cfg(test)]`,
`tests/` and `benches/` are skipped as test code. A Rust `match` without a
`_` arm must list every variant, so one with no `MuxedContract` arm stops
compiling once `stellar-xdr` 30.0.0 or `stellar-strkey` 1.0.0 is in use;
that is reported as **info, low** (plan the arm), and a `match` with `_` as
**medium, medium** (W reaches the default).

Go is parsed with the standard `go/parser`, and packages are matched by
their real import path, so a look-alike package named `strkey` is ignored.
JS/TS is read with a tokenizer, not a full parser: strings, comments,
template literals and regex literals are recognised, but expressions are
grouped by statement (`;`, `{`, `}`), not by syntax tree. Nothing in the
scanned code is run, including its regexes.

### When it reports

An allowlist (any shape except switches) is reported only when it accepts
`C` together with `G` or `M`, does not accept `W`, and the enclosing
function does not handle `W` elsewhere. In Go the enclosing function comes
from the syntax tree. In JS/TS it is the outermost brace block around the
check (class bodies are skipped, so each method is its own scope), or the
whole file at top level.

| Situation | Severity | Confidence |
|-----------|----------|-----------|
| Accepts `M` and `C` but not `W`, from an address regex or SDK checks | high | high |
| Accepts `M` and `C` but not `W`, from prefix checks or a prefix list | high | medium |
| Accepts `G` and `C` but not `M` or `W` | info | low |
| Address type switch with a contract case, no muxed-contract case, no `default` | high | medium |
| Same, with a `default` branch | medium | medium |

Accepting `M` and `C` marks a destination field, which is exactly where `W`
applies, so that case is high. A check that accepts only `G` and `C` is often
correct: a contract that will be invoked, an account to fund, or a storage
key must not be `W` (CAP-84). That case is only a hint. `--fail-on high`
fails a build only for the high/high rows.

Not reported: account-only checks (`G`, `M`), contract-only checks (`C`),
anything that already accepts `W`, and test files (`*_test.go`,
`*.test.*`, `*.spec.*`, `__tests__/`).

### Examples

Flagged (high, high):

```ts
const DESTINATION_RE = /^[GMC][A-Z2-7]{55}$/;
```

```go
return strkey.IsValidEd25519PublicKey(s) ||
	strkey.IsValidMuxedAccountEd25519PublicKey(s) ||
	strkey.IsValidContractAddress(s)
```

Not flagged:

```ts
const DESTINATION_RE = /^[GMCW][A-Z2-7]{55}(?:[A-Z2-7]{13})?$/;
```

All cases: [testdata/rules/addr-001](../testdata/rules/addr-001/README.md).

### Fix

- Destinations (payments, SAC transfers): accept `W` with
  `StrKey.isValidMuxedContract` (@stellar/stellar-sdk 17.3.0+) or
  `strkey.IsValidMuxedContractAddress` (go-stellar-sdk v0.8.0+). Regexes need
  a `W` in the prefix class and must allow 69 characters, like `M`.
- Switches: add the muxed-contract case, or make `default` return an error.
- Contract IDs to invoke and storage keys: keep rejecting `W`.

### Known false positives and negatives

- **False positive:** an `M`+`C` check for a field that can never be a muxed
  contract. There is no ignore comment yet ([#7](https://github.com/Protocol-30/stellar-p30-check/issues/7)).
- **False positive:** in JS, `W` handling in a helper called from the same
  function is not seen; only the function's own text is checked.
- **False negative:** validators built from variables, loops, `switch` on the
  first character, or a regex stored in a constant elsewhere and passed in.
- **False negative:** a regex that lists `W` but only allows 56 characters,
  which still rejects real `W` addresses ([#13](https://github.com/Protocol-30/stellar-p30-check/issues/13)).
- **False negative:** in JS, `W` handled anywhere in a top-level file
  suppresses top-level allowlists in that file.
- **False negative:** JS/TS checks spread over several statements, such as an
  `if` / `else if` chain ([#14](https://github.com/Protocol-30/stellar-p30-check/issues/14)).

## P30-XDR-001: ledger XDR

After the upgrade every ledger header carries a new CAP-88 `StellarValue`
arm, `STELLAR_VALUE_SIGNED_MS` or `STELLAR_VALUE_EMPTY_TX_SET_MS`, and the
old whole-second arms are no longer valid ([evidence.md](evidence.md) E18).
Code built on older XDR fails to decode those headers or takes the wrong
branch. This rule looks for four things.

| Situation | Severity | Confidence |
|-----------|----------|-----------|
| A file decodes ledger data and its project's SDK version has no Protocol 30 XDR (exact version) | high | high |
| Same, but the version comes from a `package.json` range | high | low |
| Vendored `.x` file: `StellarValueType` without `STELLAR_VALUE_SIGNED_MS`, or `SCAddressType` without `SC_ADDRESS_TYPE_MUXED_CONTRACT` | high | high |
| Vendored `.x` file: that member exists only inside `#ifdef` | medium | low |
| `StellarValueType` switch with old arms, no `_MS` arm, no `default` | high | medium |
| Same, with `default` | medium | medium |
| Go: `== xdr.StellarValueTypeStellarValueSigned` (or `EmptyTxSet`) in a function that never mentions the `_MS` arms | medium | medium |
| Go: `MustLcValueSignature()` on the `StellarValueExt` union (panics after the upgrade) | high | high |
| Go: `GetLcValueSignature()` on the union (finds no signature after the upgrade) | medium | high |

**Ledger decoding** means:
- **Go:** a reference to `xdr.LedgerHeader`, `LedgerHeaderHistoryEntry`, `LedgerCloseMeta`, `LedgerCloseMetaBatch` or `StellarValue` from the Stellar `xdr` package, or an import of its `ingest`, `ingest/ledgerbackend` or `historyarchive` packages.
- **JS/TS:** `LedgerHeader.fromXDR`, `LedgerHeaderHistoryEntry.fromXDR`, `LedgerCloseMeta.fromXDR` or `StellarValue.fromXDR`, or a `.getLedgers(` call. Old JS SDKs decode the headers inside `getLedgers` (E21).
- **Rust:** `from_xdr`, `from_xdr_base64`, `from_xdr_iter`, `read_xdr` or `read_xdr_iter` called on `LedgerHeader`, `LedgerHeaderHistoryEntry`, `LedgerCloseMeta` or `StellarValue`, in a project on `stellar-xdr` before 30.0.0. A `match` on `StellarValueExt` with an old arm, no `_MS` arm and a `_` arm is also reported (medium, medium).

The SDK version comes from the same resolution as P30-DEP-001: the closest `go.mod`, the closest npm lockfile or `package.json`, or the closest `Cargo.lock` or `Cargo.toml` above the file. In npm workspaces, the copy under `packages/web/node_modules` applies to `packages/web`. The finding is on the line that decodes, and its evidence names the manifest line the version came from. With no resolvable SDK, nothing is reported.

The signature accessors are not reported when the same function also handles the `_MS` arms or calls `LedgerCloseValueSignature()`, or when they are called on a specific arm, such as `MustSignedMsValue().LcValueSignature`.

Fixes:
- **SDK:** upgrade to go-stellar-sdk v0.8.0+ or @stellar/stellar-sdk 17.3.0+; 16.4.x also decodes Protocol 30 ledgers.
- **Switches:** add the `_MS` cases. They carry the same fields plus `closeTimeMs`.
- **Signatures:** use `LedgerCloseValueSignature()` (go-stellar-sdk v0.8.0+).
- **Vendored `.x` files:** update them from stellar-xdr `curr` and regenerate.

All cases: [testdata/rules/xdr-001](../testdata/rules/xdr-001/README.md).

Known false positives and negatives:
- **False positive:** a decoder that only reads historical ledgers from before the upgrade keeps working on an old SDK.
- **False positive:** a `StellarValueType` comparison whose branch does not matter for the new arms.
- **False negative:** decoding through helpers in another file or package, raw `UnmarshalBinary` calls on untyped buffers, and generic `fromXDR` wrappers.
- **False negative:** XDR decoders in other languages, and generated code from `.x` files that are not in the repository.

## P30-TS-001: close times

CAP-88 makes the effective close time millisecond-based. The whole-second
`closeTime` (Go `CloseTime`, RPC `LedgerCloseTime`, Horizon `ClosedAt`; JS
`closeTime`, `ledgerCloseTime`, `closed_at`, `closedAt`) can now be the same
for consecutive ledgers (E18).

| Situation | Severity | Confidence |
|-----------|----------|-----------|
| Dividing (or `%`) by the difference of two close times: `a - b`, `a.Sub(b)`, through conversions and `.Seconds()` | medium | medium |
| Comparing two close times: `<`, `>`, `<=`, `>=`, `==`, `!=`, `Before`, `After`, `Equal` | info | low |

The divisor can become 0. A comparison may assume close times strictly
increase; that is only a hint, because comparing two times is often fine.
Comparing one close time with a deadline, `CloseTimeMs` values, and ledger
sequence numbers are not reported. In JS a close time must be a member
access (`.closeTime`), so a local variable called `closeTime` is ignored.

Fix: guard the divisor, or use `closeTimeMs`, which strictly increases.
Ledger sequence numbers still increase by one per ledger.

In Rust (Soroban contracts), the close time is `env.ledger().timestamp()`,
which may repeat after CAP-88 (E18):

| Situation | Severity | Confidence |
|-----------|----------|-----------|
| Dividing (or `%`) by a group that subtracts from `ledger().timestamp()` | medium | medium |
| `ledger().timestamp()` as the key of `.set(..)`, `.get(..)` or `.has(..)` | info | low |
| `ledger().timestamp()` compared with a value named `*timestamp` or `*_ts` | info | low |

Comparing the timestamp with a deadline, and keys built from
`ledger().sequence()`, are not reported.

All cases: [testdata/rules/ts-001](../testdata/rules/ts-001/README.md).

Known false positives and negatives:
- **False positive:** a JS object field called `closeTime` that is not a ledger close time (for example opening hours) ([#15](https://github.com/Protocol-30/stellar-p30-check/issues/15)).
- **False negative:** differences stored in a variable before dividing, durations from `time.Since`, and close times read through getters with other names.
