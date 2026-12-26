# Evidence log

This file separates **verified facts** (with where and when they were
checked) from **design assumptions**. Rules may only encode verified facts.
When a fact changes, follow the update process at the bottom.

Last checked: **2026-10-25** (UTC), from a sandbox whose network proxy allowed
`raw.githubusercontent.com`, `proxy.golang.org` and `registry.npmjs.org`, but
refused `stellar.org`, `github.com` web pages and `go.dev`.

## Verified for Phases 1–5 (2026-10-25)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E1 | CAP-84 "Muxed Contract Addresses": status Implemented, protocol version 30. Adds `SC_ADDRESS_TYPE_MUXED_CONTRACT = 5` to `SCAddressType` (contract id + `uint64` id). Strkey version byte `22 << 3` = `0xb0`, prefix letter `W`, 40-byte payload; normative definition deferred to SEP-23. "Downstream consumers that parse `SCAddress` will need to handle the new variant and the new strkey type." | https://raw.githubusercontent.com/stellar/stellar-protocol/master/core/cap-0084.md | Read CAP text |
| E2 | CAP-88 "Millisecond-Resolution Close Times": status Implemented, protocol version 30. Adds `StellarValueType` arms `STELLAR_VALUE_SIGNED_MS = 3` and `STELLAR_VALUE_EMPTY_TX_SET_MS = 4`; after the upgrade the whole-second types are invalid. | https://raw.githubusercontent.com/stellar/stellar-protocol/master/core/cap-0088.md | Read CAP text |
| E3 | CAP-87 "Host functions for ML-DSA signature verification": status Implemented, protocol version 30. Adds host functions; no MVP rule targets it. | https://raw.githubusercontent.com/stellar/stellar-protocol/master/core/cap-0087.md | Read CAP preamble |
| E4 | Official Go SDK module path is `github.com/stellar/go-stellar-sdk`; latest version `v0.9.0` (checked 2026-11-15), published 2026-11-10T14:46:09Z, tag commit `5410d3410e212331399d1518cc13150279969dac`, `go.mod` `go 1.25.0`. Previously `v0.8.0`, published 2026-10-20T21:30:21Z, tag commit `921a5b16af9a72d973ab9ba666e96ad8bf2f6ce4` (the P30 threshold). | https://proxy.golang.org/github.com/stellar/go-stellar-sdk/@latest | Module proxy query |
| E5 | `go-stellar-sdk` v0.8.0's `go.mod` declares `go 1.25.0`. | https://proxy.golang.org/github.com/stellar/go-stellar-sdk/@v/v0.8.0.mod | Module proxy |
| E6 | `go-stellar-sdk` v0.8.0 CHANGELOG: "xdr: Protocol 30 support (CAP-0084, CAP-0087, CAP-0088)"; adds `ScAddressTypeScAddressTypeMuxedContract`, `StellarValueTypeStellarValueSignedMs`, `StellarValueTypeStellarValueEmptyTxSetMs`, and `strkey.VersionByteMuxedContract` (`W...`). It states every ledger after the P30 upgrade uses an `_MS` arm, "so earlier SDK versions cannot decode them", and that the generated `GetLcValueSignature()` only reads the `SIGNED` arm. | v0.8.0 module zip from proxy.golang.org (`CHANGELOG.md`, `strkey/main.go`) | Downloaded and grepped the module zip |
| E7 | npm `@stellar/stellar-sdk` dist-tags: `latest` = 17.5.0 (2026-12-02T21:45:38Z, checked 2026-12-06; `engines.node` `>=22.12.0`), `lts-16` = 16.4.1. Previously `latest` = 17.4.0 (2026-10-25T11:30:46Z). 16.4.0 published 2026-10-21T20:44:03Z; 17.3.0 published 2026-10-21T19:14:25Z. `engines.node`: 17.3.0 `>=22.12.0`, 16.4.0 `>=22.0.0`. | https://registry.npmjs.org/@stellar/stellar-sdk | Registry metadata |
| E8 | In the published 16.4.0 tarball, the generated XDR includes `STELLAR_VALUE_SIGNED_MS` and `scAddressTypeMuxedContract`, but no `muxedContractFromStrkey` / `muxedContractToStrkey` helpers were found. In 17.3.0 all of these are present. | npm tarballs for 16.4.0 and 17.3.0 | Text search of `lib/` and `types/` (an observation, not a full capability audit) |
| E9 | Latest Go toolchains on the module proxy: go1.27.5 and go1.26.12 (checked 2026-12-09; previously go1.27.4 and go1.26.11, checked 2026-11-11), so the supported Go releases are 1.27 and 1.26. | https://proxy.golang.org/golang.org/toolchain/@v/list | Module proxy |

## Verified for Phase 8.2, the SDK version check (2026-10-27)

These rows back every version boundary in `internal/deps/capabilities.go`.
Markers searched for: Go — `StellarValueTypeStellarValueSignedMs` in
`xdr/xdr_generated.go` (CAP-88 XDR) and `VersionByteMuxedContract` in
`strkey/main.go` (`W` strkey); JS — `stellarValueSignedMs` (CAP-88 XDR),
`scAddressTypeMuxedContract` (CAP-84 XDR arm) and `encodeMuxedContract`
(`W` strkey) anywhere in the published package.

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E10 | `go-stellar-sdk` releases: v0.1.0 (2025-12-11) through v0.7.3 (2026-08-20), then v0.8.0 (2026-10-20). v0.1.0, v0.5.0, v0.6.1, v0.7.0 and v0.7.3 contain neither marker; v0.8.0 contains both. Every release before v0.7.3 was published before CAP-88 was created (2026-08-21). | https://proxy.golang.org/github.com/stellar/go-stellar-sdk/@v/list and each `.info`/`.zip` | Downloaded module zips and searched |
| E11 | `github.com/stellar/go` README: "REPOSITORY DEPRECATED … moved to github.com/stellar/go-stellar-sdk". Its latest version `v0.0.0-20251210100531-aab2ea4aca88` (2025-12-10) contains neither marker. | https://proxy.golang.org/github.com/stellar/go/@latest and its zip | Downloaded and searched |
| E12 | `@stellar/stellar-sdk`: every release 15.0.0–16.3.1 and 17.0.0–17.2.1 has no marker; 16.4.0 and 16.4.1 have both XDR markers but not `encodeMuxedContract`; 17.3.0, 17.4.0 and 17.5.0 (checked 2026-12-06) have all three. All releases before 15.0.0 were published by 2026-03-04 (14.6.1), before CAP-84 (2026-06-24) and CAP-88 (2026-08-21) were created. Pre-releases: 16.0.0-rc.1/2, 17.0.0-rc.1/2 (not inspected). | https://registry.npmjs.org/@stellar/stellar-sdk and the tarballs of all 19 releases 15.0.0–17.5.0 | Downloaded and searched |
| E13 | `@stellar/stellar-base` latest is 15.0.0 (2026-03-30) and has no marker. `@stellar/stellar-sdk` 16.0.0 and 17.0.0 do not depend on `@stellar/stellar-base` (they bundle it). | https://registry.npmjs.org/@stellar/stellar-base, SDK `package.json` files | Registry metadata and tarball |
| E14 | Unscoped npm `stellar-sdk` (latest 13.3.0, 2025-04-21) and `stellar-base` (latest 13.1.0, 2025-03-28) are deprecated: "This package has moved to @stellar/…". | https://registry.npmjs.org/stellar-sdk, https://registry.npmjs.org/stellar-base | Registry metadata |

## Verified for Phase 8.3, the `W` address check (2026-10-27)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E15 | SEP-23 v1.4.0 (updated 2026-09-18, status Active) defines `STRKEY_MUXED_CONTRACT`, version byte `22 << 3`, prefix `W`. Its test vector `WA7QYNF7SOWQ3GLR2BGMZEHXAVIRZA4KVWLTJJFC7MGXUA74P7UJUAAAAAAAAAAAAAWWC` (69 characters) is muxed contract `CA7QYNF7SOWQ3GLR2BGMZEHXAVIRZA4KVWLTJJFC7MGXUA74P7UJUWDA` with id 0. Prefixes in the table: G, M, S, T, X, P, C, L, B, W. | https://raw.githubusercontent.com/stellar/stellar-protocol/master/ecosystem/sep-0023.md | Read SEP text |
| E16 | Go SDK v0.8.0 names: `strkey.IsValidEd25519PublicKey` (G), `IsValidMuxedAccountEd25519PublicKey` (M), `IsValidContractAddress` (C), `IsValidMuxedContractAddress` (W), `VersionByteContract`, `VersionByteMuxedContract`; `xdr.ScAddressTypeScAddressTypeContract` = 1, `...MuxedContract` = 5. JS SDK 17.3.0 names: `StrKey.isValidEd25519PublicKey`, `isValidMed25519PublicKey`, `isValidContract`, `isValidMuxedContract`; `xdr.ScAddressType` members `scAddressTypeContract`, `scAddressTypeMuxedContract`. | v0.8.0 module zip (`strkey/main.go`, `xdr/xdr_generated.go`); 17.3.0 tarball (`lib/axios/esm/base/strkey.d.ts`, generated XDR types) | Downloaded and searched |
| E17 | Running P30-ADDR-001 on the SDKs themselves: go-stellar-sdk v0.7.3 gives 10 findings (strkey version-byte and `ScAddress` switches without a muxed-contract case), v0.8.0 gives 0. `@stellar/stellar-sdk` 16.3.1 and 16.4.0 give 8 medium findings (the `Address` class switches) and 4 info; 17.3.0, 17.4.0 and 17.5.0 give 4 info (`fundAddress`, which correctly accepts only G or C). | The packages from E10 and E12 | `p30check scan` on the unpacked packages |

## Verified for Phase 8.4, the ledger XDR and close-time checks (2026-10-27)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E18 | CAP-88 semantics: the effective close time is `closeTimeMs`; `closeTime` must equal `closeTimeMs / 1000`; the minimum increment between ledgers drops from one second to one millisecond, so "consecutive ledgers may share the same whole-second `closeTime`"; the Soroban `ledger_timestamp` may repeat; the first ledger carrying an `_MS` arm is the one after the upgrade ledger, and from then on the whole-second arms are invalid. "Downstream consumers of `closeTime` must update their XDR definitions to decode the new union arms." | https://raw.githubusercontent.com/stellar/stellar-protocol/master/core/cap-0088.md | Read CAP text |
| E19 | stellar-xdr commit `bd7b53f57b6ccd23ca942bbb97c724208e3db90e` (the CAP-88 diff base): `enum StellarValueType` ends at `STELLAR_VALUE_EMPTY_TX_SET = 2`; `SC_ADDRESS_TYPE_MUXED_CONTRACT = 5` is inside `#ifdef CAP_0084_MUXED_CONTRACT`. Commit `579a90b2654e3811e8b672e128a5e094c7325b27` (`curr` on 2026-10-27): both are present with no `#ifdef`. go-stellar-sdk v0.7.3 ships the older `.x` files in `xdr/`. | raw.githubusercontent.com/stellar/stellar-xdr at both commits; `git ls-remote` for `curr` | Downloaded, compared byte for byte with the pinned commit |
| E20 | go-stellar-sdk v0.8.0: `StellarValueType` constants `...Basic` 0, `...Signed` 1, `...EmptyTxSet` 2, `...SignedMs` 3, `...EmptyTxSetMs` 4; `StellarValueExt` arm accessors `Get/MustLcValueSignature`, `Get/MustProposedValue`, `Get/MustSignedMsValue`, `Get/MustProposedMsValue`; `StellarValueExt.LedgerCloseValueSignature()` (absent in v0.7.3) checks all four arms. Whole-second close-time fields: `StellarValue.CloseTime` (`TimePoint`), RPC `LedgerCloseTime`, Horizon `ClosedAt`. | v0.8.0 and v0.7.3 module zips (`xdr/xdr_generated.go`, `xdr/stellar_value.go`, `protocols/`) | Downloaded and searched |
| E21 | `@stellar/stellar-sdk` 16.3.1 decodes ledger XDR inside the SDK: `rpc/parsers.js` calls `LedgerCloseMeta.fromXDR` and `LedgerHeaderHistoryEntry.fromXDR` on `getLedgers` responses. JS `StellarValueType` members are `stellarValueBasic`, `stellarValueSigned`, `stellarValueEmptyTxSet`, `stellarValueSignedMs`, `stellarValueEmptyTxSetMs` (17.3.0 types). | 16.3.1 and 17.3.0 tarballs | Downloaded and searched |
| E22 | Running P30-XDR-001 on the SDKs: go-stellar-sdk v0.7.3 gives 8 findings (its vendored `Stellar-ledger.x` and `Stellar-contract.x`, and 6 generated `StellarValueType` switches without `_MS` arms); v0.8.0 gives 0. P30-TS-001 gives 0 on both, and both rules give 0 on `@stellar/stellar-sdk` 16.3.1 and 17.3.0. | The packages from E10 and E12 | `p30check scan` on the unpacked packages |

## Protocol 30 activation (checked 2026-12-21)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E23 | Stellar's Software Versions page: "Testnet activated Protocol 30 on November 3, 2026 at 1700 UTC, at ledger 5,540,313" and "Mainnet activated Protocol 30 on November 23, 2026 at 1700 UTC, at ledger 65,633,432". Both list Stellar Core `30.0.0` and XDR `v30.0`. | https://raw.githubusercontent.com/stellar/stellar-docs/main/docs/networks/software-versions.mdx (source of https://developers.stellar.org/docs/networks/software-versions, which this session cannot reach) | Read page source |

## Rust crates (checked 2026-12-23)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E24 | `stellar-xdr` releases 20.0.0 through 28.0.1, then 30.0.0 (there is no 29.x; 0.0.1–0.0.17 are yanked). In 30.0.0 `StellarValueType` has `SignedMs = 3` and `EmptyTxSetMs = 4`, and `ScAddressType` has `MuxedContract = 5`, none behind a feature. In 28.0.1 there is no `SignedMs`/`EmptyTxSetMs`, and `MuxedContract` exists only under the non-default feature `cap_0084_muxed_contract`. 30.0.0 depends on `stellar-strkey ^1.0.0`; 28.0.1 on `^0.0.13`. | https://index.crates.io/st/el/stellar-xdr and https://static.crates.io/crates/stellar-xdr/stellar-xdr-{28.0.1,30.0.0}.crate | Read the sparse index; downloaded both crates and searched `src/generated/` |
| E25 | `stellar-strkey` 1.0.0 defines `MUXED_CONTRACT: u8 = 22 << 3; // 'W' prefix` in `src/typ.rs`; 0.0.16 has no muxed-contract type. Releases: 0.0.8 … 0.0.18, 1.0.0, 1.0.1. | https://index.crates.io/st/el/stellar-strkey and https://static.crates.io/crates/stellar-strkey/stellar-strkey-{0.0.16,1.0.0}.crate | Read the index; downloaded and searched both crates |
| E26 | `soroban-sdk` 29.0.0 and 29.0.1 pin `stellar-xdr =28.0.0` and `stellar-strkey =0.0.16`; 30.0.0-rc.1, 30.0.0 and 30.1.0 pin `stellar-xdr =30.0.0` and `stellar-strkey =1.0.0`. `soroban-env-host` 29.0.2 and older depend on `stellar-strkey ^0.0.13`; 30.0.0 and 30.0.1 on `^1.0.0`. | https://index.crates.io/so/ro/soroban-sdk and https://index.crates.io/so/ro/soroban-env-host | Read the dependency lists in the sparse index |

## Real Testnet ledgers (checked 2026-12-23)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E27 | Testnet ledger 5,540,312 has header version 29; 5,540,313 (the upgrade ledger) has version 30 and still uses `STELLAR_VALUE_SIGNED`; 5,540,314 and 6,401,940 use `STELLAR_VALUE_SIGNED_MS`, with `closeTime` equal to `closeTimeMs / 1000`. `go-stellar-sdk` v0.7.3 decodes the first two and fails on the other two ("'3' is not a valid StellarValueType enum value"); v0.8.0 decodes all four. `@stellar/stellar-sdk` 16.3.1 fails on the `_MS` ledgers ("unknown StellarValueType member for value 3"); 17.3.0 decodes all of them. | `header_xdr` of https://horizon-testnet.stellar.org/ledgers/{5540312,5540313,5540314,6401940}, saved in [testdata/ledgers/testnet](../testdata/ledgers/testnet/README.md) | Decoded by hand in `internal/rules/realledger_test.go`; decoded with each SDK by a throwaway program outside this repository (`xdr.SafeUnmarshalBase64` into `xdr.LedgerHeader` for Go; `xdr.LedgerHeader.fromXDR` from the published `dist/stellar-sdk.js` for JS) |

## Python and Java SDKs (checked 2026-12-23)

| # | Fact | Source (as fetched) | How it was checked |
|---|------|---------------------|--------------------|
| E28 | PyPI `stellar-sdk` 17.0.0 (uploaded 2026-10-30) is the first release whose `stellar_sdk/xdr` has `STELLAR_VALUE_SIGNED_MS` and `SC_ADDRESS_TYPE_MUXED_CONTRACT`, and whose `strkey.py` has `encode_muxed_contract`, `decode_muxed_contract` and `is_valid_muxed_contract`. 15.0.0, 16.0.0, 16.1.0 and 16.1.1 have none of them; 17.0.2 and 17.1.0 have all. | https://pypi.org/pypi/stellar-sdk/json and the wheels it lists for each version | Downloaded the wheels and searched the source |
| E29 | Maven `network.lightsail:stellar-sdk` 6.0.0 (published 2026-10-28) is the first release whose `StellarValueType` has `STELLAR_VALUE_SIGNED_MS` and `STELLAR_VALUE_EMPTY_TX_SET_MS`, whose `SCAddressType` has `SC_ADDRESS_TYPE_MUXED_CONTRACT`, and whose `StrKey` has `encodeMuxedContract`, `decodeMuxedContract` and `isValidMuxedContract`. 4.0.1 and 5.0.0 have none; 6.1.0 has all. | https://repo1.maven.org/maven2/network/lightsail/stellar-sdk/ (metadata and the jars) | Downloaded the jars and read the class constant pools |

The Python and Java SDKs were not run against the real ledgers of E27,
because their XDR code needs libraries (`xdrlib3`, Gson) that this session
did not install.

## Reported by the planning package, not re-verified here

`stellar.org` was unreachable from this session, so these come from the
planning package's `SOURCES.md` (checked 2026-10-25 by its author) and are
**not** re-verified:

- Bell/Protocol 30 Upgrade Guide (last updated 2026-10-23):
  https://stellar.org/blog/developers/bell-protocol-30-upgrade-guide —
  proposed Testnet vote 2026-11-03 17:00 UTC and Mainnet vote 2026-11-23
  17:00 UTC (votes, not guaranteed activation); JS SDK 17.3.0 supports P30
  and `W`; maintenance 16.4.0 decodes P30 ledgers but not `W` addresses; Go
  SDK v0.8.0 listed; app-specific validators must accept `W` even after an
  SDK update.
- Protocol 30 overview:
  https://stellar.org/blog/developers/introducing-bell-protocol-30-on-stellar
- Stellar Core v30.0.0 release: https://github.com/stellar/stellar-core/releases

E6 and E8 are consistent with the guide's SDK claims. The vote dates are only
used as text in report limitations, never in rule logic. E23 records that both
votes went through and Protocol 30 activated on those dates.

## Not yet verified (blocks the named rule)

| Open question | Blocks |
|---------------|--------|
| Final SEP-23 text for the muxed-contract strkey | P30-ADDR-001 remediation text |
| Protocol 30 support of npm pre-releases (16.0.0-rc.x, 17.0.0-rc.x) | Reported as "could not be verified" until checked |
| Community SDKs with no evidence row above (Flutter, .NET, PHP, ...) | Out of scope for P30-DEP-001 |

## Design assumptions (not facts)

- Rule IDs, severities, confidence policy, CLI flags, exit codes, JSON field
  names and the ignored-directory list are this project's design choices.
- **Later releases keep a capability.** A version newer than the first one
  with a feature is assumed to have it (e.g. 17.5.0, v0.9.0, 16.4.2). Removing
  Protocol 30 support would be a breaking change; re-check when new majors
  ship. Exception: versions above the last known release of the deprecated
  or frozen packages (E13, E14) are reported as unverified.
- `go 1.25.0` in `go.mod` matches the Go SDK floor (E5) so the SDK can be
  imported later without raising it; CI tests on the supported releases (E9).
  The scanner currently imports nothing outside the standard library.

## Updating evidence

1. Fetch the primary source (CAP text, registry/proxy metadata, release
   notes) and record URL, date and method in the table above.
2. Change rule data only in the same commit as the evidence row it relies on.
3. Add or update a fixture that fails without the change.
