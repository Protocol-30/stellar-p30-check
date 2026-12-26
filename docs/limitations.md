# Limitations

## What this build does

- Discovers Go, JavaScript/TypeScript and Rust manifests, lockfiles and sources,
  and Python and Java (Maven, Gradle) manifests and lockfiles
  under one directory and reports them, with every skipped entry and why.
- Produces a deterministic text or JSON report and a CI-friendly exit code.
- Runs four rules: SDK versions (P30-DEP-001), address checks that reject
  `W` (P30-ADDR-001), ledger decoding that fails on CAP-88 ledgers
  (P30-XDR-001) and close-time assumptions (P30-TS-001); see
  [rules.md](rules.md).

## What this build does not do

- The source rules recognise specific shapes only (see
  [rules.md](rules.md)). JavaScript and TypeScript are tokenized, not
  parsed, and nothing is traced across files. An empty findings list means
  none of those shapes were found, not that the code is compatible.
- Test files are not scanned by the source rules.
- `yarn.lock` and `pnpm-lock.yaml` are not read; ranges in `package.json`
  are judged at their lowest allowed version, with low confidence.
- It never runs, builds or imports the scanned code, and makes no network or
  RPC calls. It cannot observe runtime behaviour.

## Limits of static scanning

- Static matches are indications. A high-confidence finding is strong
  evidence to review, not proof of breakage; no findings is not proof of
  compatibility.
- Source rules cover Go, JS/TS and Rust. Rust is tokenized, not parsed, like
  JS/TS, and macros are not expanded. For Python and Java only the SDK
  version is checked (P30-DEP-001); their source is not inspected. Other
  SDKs are not inspected.
- Code in ignored directories (`vendor`, `node_modules`, `dist`, `target`, ...),
  symlinked directories, and files over the size limit (16 MiB by default)
  is not inspected. Vendored or bundled copies of an old SDK can therefore be missed.
- Generated files are recognised only by name (`*.min.js`, `*.d.ts`).
  Generated Go files with a `Code generated ... DO NOT EDIT.` header are
  still listed as sources.
- Reports still describe the Protocol 30 dates (Testnet 2026-11-03,
  Mainnet 2026-11-23, both 17:00 UTC) as upgrade votes, not guaranteed
  activations. Both upgrades have since activated on those dates
  ([evidence.md](evidence.md) E23).

## Known false-positive / false-negative cases

Listed per rule in [rules.md](rules.md).
