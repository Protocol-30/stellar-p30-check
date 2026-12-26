package deps

// Ecosystem names a package registry.
type Ecosystem string

const (
	Go    Ecosystem = "go"
	NPM   Ecosystem = "npm"
	Cargo Ecosystem = "cargo"
	PyPI  Ecosystem = "pypi"
	Maven Ecosystem = "maven"
)

// Support is whether a package version has a Protocol 30 capability.
type Support int

const (
	Unknown Support = iota
	No
	Yes
	// NotApplicable: the package has nothing to do with this capability,
	// for example a strkey crate and ledger decoding.
	NotApplicable
)

// Assessment is the matrix verdict for one package version.
type Assessment struct {
	// LedgerXDR: the XDR definitions include the CAP-88 StellarValue arms,
	// so ledger headers closed after the upgrade decode.
	LedgerXDR Support
	// MuxedContract: CAP-84 W strkey encode/decode support.
	MuxedContract Support
	// ContractSDK marks a package that contracts are built and tested
	// against (soroban-sdk, soroban-env-host) rather than one that tools
	// use to read the network. An old one is a medium finding: local tests
	// and simulation follow the old protocol, but nothing decodes ledgers.
	ContractSDK bool
	Basis       string // why, in one sentence
	Remediation string
	References  []string
}

// Reference URLs shared by findings.
const (
	RefCAP84       = "https://github.com/stellar/stellar-protocol/blob/master/core/cap-0084.md"
	RefCAP88       = "https://github.com/stellar/stellar-protocol/blob/master/core/cap-0088.md"
	RefUpgrade     = "https://stellar.org/blog/developers/bell-protocol-30-upgrade-guide"
	RefGoChangelog = "https://github.com/stellar/go-stellar-sdk/blob/v0.8.0/CHANGELOG.md"
	RefJSSDK       = "https://www.npmjs.com/package/@stellar/stellar-sdk"
	RefRustXDR     = "https://crates.io/crates/stellar-xdr"
	RefRustStrkey  = "https://crates.io/crates/stellar-strkey"
	RefSorobanSDK  = "https://crates.io/crates/soroban-sdk"
	RefPySDK       = "https://pypi.org/project/stellar-sdk/"
	RefJavaSDK     = "https://central.sonatype.com/artifact/network.lightsail/stellar-sdk"
)

// matrix maps each tracked package to its verdict function. Every version
// boundary is recorded in docs/evidence.md (rows E10-E14).
var matrix = map[Ecosystem]map[string]func(Version) Assessment{
	Go: {
		"github.com/stellar/go-stellar-sdk": goSDK,
		"github.com/stellar/go":             goLegacy,
	},
	NPM: {
		"@stellar/stellar-sdk":  jsSDK,
		"@stellar/stellar-base": jsBase,
		"stellar-sdk":           unscoped("stellar-sdk", "13.3.0"),
		"stellar-base":          unscoped("stellar-base", "13.1.0"),
	},
	Cargo: {
		"stellar-xdr":      rustXDR,
		"stellar-strkey":   rustStrkey,
		"soroban-sdk":      sorobanCrate("soroban-sdk"),
		"soroban-env-host": sorobanCrate("soroban-env-host"),
	},
	PyPI: {
		"stellar-sdk": firstFull("stellar-sdk", "17.0.0", RefPySDK, "Python stellar-sdk"),
	},
	Maven: {
		"network.lightsail:stellar-sdk": firstFull("network.lightsail:stellar-sdk", "6.0.0", RefJavaSDK, "Java stellar-sdk"),
	},
}

// Tracked reports whether the matrix covers a package.
func Tracked(eco Ecosystem, name string) bool {
	_, ok := matrix[eco][name]
	return ok
}

// Assess returns the matrix verdict for an exact version of a tracked
// package. ok is false for packages the matrix does not cover.
func Assess(eco Ecosystem, name string, v Version) (a Assessment, ok bool) {
	assess, ok := matrix[eco][name]
	if !ok {
		return Assessment{}, false
	}
	return assess(v), true
}

var (
	goSDKFirstP30   = must("0.8.0")
	jsXDRFirst16    = must("16.4.0")
	jsLine17        = must("17.0.0")
	jsFirstFull     = must("17.3.0")
	jsBaseLastKnown = must("15.0.0")
)

const goFix = "Upgrade to github.com/stellar/go-stellar-sdk v0.8.0 or later (it requires Go 1.25.0 or newer)."

// goSDK: v0.8.0 is the first release with Protocol 30 XDR and the W strkey;
// v0.7.3 and earlier releases lack both (E10).
func goSDK(v Version) Assessment {
	refs := []string{RefGoChangelog, RefCAP88, RefCAP84}
	switch {
	case !v.Less(goSDKFirstP30):
		return Assessment{LedgerXDR: Yes, MuxedContract: Yes, References: refs,
			Basis: "v0.8.0 added Protocol 30 XDR and the W muxed-contract strkey"}
	case v.IsPrerelease():
		return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
			Basis:       "pre-release or pseudo-version older than v0.8.0; it may or may not include the Protocol 30 changes",
			Remediation: goFix}
	}
	return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
		Basis:       "releases before v0.8.0 lack the CAP-88 ledger close-value XDR arms and the CAP-84 W strkey, so they cannot decode ledger headers closed after the upgrade",
		Remediation: goFix}
}

// goLegacy: github.com/stellar/go is deprecated in favour of
// go-stellar-sdk; its latest version (2025-12-10) has no Protocol 30 support (E11).
func goLegacy(Version) Assessment {
	return Assessment{LedgerXDR: No, MuxedContract: No,
		References:  []string{RefGoChangelog, RefCAP88, RefCAP84},
		Basis:       "github.com/stellar/go is deprecated and its final version has no Protocol 30 XDR or W strkey support",
		Remediation: "Migrate to github.com/stellar/go-stellar-sdk v0.8.0 or later (it requires Go 1.25.0 or newer)."}
}

const jsFix = "Upgrade to @stellar/stellar-sdk 17.3.0 or later."

// jsSDK: 16.4.x has Protocol 30 XDR but no W strkey helpers; 17.0.0-17.2.1
// and everything before 16.4.0 lack both; 17.3.0+ has both (E12).
func jsSDK(v Version) Assessment {
	refs := []string{RefUpgrade, RefCAP88, RefCAP84, RefJSSDK}
	switch {
	case !v.Less(jsFirstFull):
		return Assessment{LedgerXDR: Yes, MuxedContract: Yes, References: refs,
			Basis: "17.3.0 added Protocol 30 XDR and W muxed-contract strkey support"}
	case v.IsPrerelease():
		return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
			Basis: "pre-release older than 17.3.0; its Protocol 30 support was not verified", Remediation: jsFix}
	case !v.Less(jsXDRFirst16) && v.Less(jsLine17):
		return Assessment{LedgerXDR: Yes, MuxedContract: No, References: refs,
			Basis:       "the 16.4.x maintenance line decodes Protocol 30 ledgers but has no W muxed-contract strkey support",
			Remediation: jsFix + " Stay on 16.4.x only if the app never parses, validates or displays contract addresses."}
	}
	return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
		Basis:       "this version lacks the CAP-88 ledger close-value XDR arms and the CAP-84 W strkey; only 16.4.x and 17.3.0+ decode Protocol 30 ledgers",
		Remediation: jsFix}
}

// jsBase: no @stellar/stellar-base release up to 15.0.0 has Protocol 30
// support; the SDK bundles its own copy since 16.0.0 (E13).
func jsBase(v Version) Assessment {
	refs := []string{RefCAP88, RefCAP84, RefJSSDK}
	fix := "Drop the direct @stellar/stellar-base dependency and use @stellar/stellar-sdk 17.3.0 or later, which bundles the base library."
	if jsBaseLastKnown.Less(v) {
		return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
			Basis: "newer than the last verified release (15.0.0); its Protocol 30 support was not verified", Remediation: fix}
	}
	return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
		Basis:       "no @stellar/stellar-base release up to 15.0.0 has Protocol 30 XDR or W strkey support",
		Remediation: fix}
}

// unscoped: the old unscoped npm names are deprecated; their final
// releases predate Protocol 30 (E14).
func unscoped(name, last string) func(Version) Assessment {
	lastV := must(last)
	return func(v Version) Assessment {
		refs := []string{RefCAP88, RefCAP84, RefJSSDK}
		fix := "Replace " + name + " with @stellar/stellar-sdk 17.3.0 or later."
		if lastV.Less(v) {
			return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
				Basis: "newer than the last known release (" + last + ") of this deprecated package", Remediation: fix}
		}
		return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
			Basis:       name + " is deprecated; its final release (" + last + ") predates Protocol 30",
			Remediation: fix}
	}
}

var (
	rustXDRFirstP30  = must("30.0.0")
	rustStrkeyFirstW = must("1.0.0")
	sorobanFirstP30  = must("30.0.0")
)

// rustXDR: 30.0.0 is the first stellar-xdr release with the CAP-88
// StellarValue arms; 28.x carries the CAP-84 MuxedContract arm only behind
// the non-default cap_0084_muxed_contract feature, and there is no 29.x (E24).
func rustXDR(v Version) Assessment {
	refs := []string{RefRustXDR, RefCAP88, RefCAP84}
	fix := "Upgrade to stellar-xdr 30.0.0 or later."
	switch {
	case !v.Less(rustXDRFirstP30):
		return Assessment{LedgerXDR: Yes, MuxedContract: Yes, References: refs,
			Basis: "30.0.0 added the CAP-88 ledger close-value arms and the CAP-84 muxed contract address type"}
	case v.IsPrerelease() && v.Major == 30:
		return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
			Basis: "pre-release of 30.0.0; its Protocol 30 support was not verified", Remediation: fix}
	}
	return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
		Basis:       "releases before 30.0.0 lack the CAP-88 SignedMs and EmptyTxSetMs ledger close-value arms, so they cannot decode ledger headers closed after the upgrade",
		Remediation: fix}
}

// rustStrkey: 1.0.0 is the first stellar-strkey release with the W
// muxed-contract version byte; 0.0.16 and earlier lack it (E25).
func rustStrkey(v Version) Assessment {
	refs := []string{RefRustStrkey, RefCAP84}
	fix := "Upgrade to stellar-strkey 1.0.0 or later."
	if !v.Less(rustStrkeyFirstW) {
		return Assessment{LedgerXDR: NotApplicable, MuxedContract: Yes, References: refs,
			Basis: "1.0.0 added the W muxed-contract strkey"}
	}
	return Assessment{LedgerXDR: NotApplicable, MuxedContract: No, References: refs,
		Basis:       "releases before 1.0.0 have no W muxed-contract strkey, so they reject CAP-84 addresses",
		Remediation: fix}
}

// sorobanCrate: soroban-sdk and soroban-env-host 30.0.0 are the first
// releases built on stellar-xdr 30.0.0 and stellar-strkey 1.0.0; every 29.x
// and older release pins stellar-xdr 28.0.0 or older and stellar-strkey
// 0.0.16 or older (E26).
func sorobanCrate(name string) func(Version) Assessment {
	return func(v Version) Assessment {
		refs := []string{RefSorobanSDK, RefCAP88, RefCAP84, RefUpgrade}
		fix := "Upgrade to " + name + " 30.0.0 or later, then rebuild and rerun the tests."
		switch {
		case !v.Less(sorobanFirstP30):
			return Assessment{LedgerXDR: Yes, MuxedContract: Yes, ContractSDK: true, References: refs,
				Basis: "30.0.0 is built on stellar-xdr 30.0.0 and stellar-strkey 1.0.0"}
		case v.IsPrerelease() && v.Major == 30:
			return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, ContractSDK: true, References: refs,
				Basis: "pre-release of 30.0.0; its Protocol 30 support was not verified", Remediation: fix}
		}
		return Assessment{LedgerXDR: No, MuxedContract: No, ContractSDK: true, References: refs,
			Basis:       "releases before 30.0.0 are built on stellar-xdr 28.0.0 or older and stellar-strkey 0.0.16 or older, so local tests and simulation follow pre-Protocol 30 rules and its strkey code rejects W addresses",
			Remediation: fix}
	}
}

// firstFull covers SDKs whose first Protocol 30 release added the ledger
// XDR arms and the W strkey together: Python stellar-sdk 17.0.0 (E28) and
// Java network.lightsail:stellar-sdk 6.0.0 (E29).
func firstFull(name, first, ref, project string) func(Version) Assessment {
	firstV := must(first)
	return func(v Version) Assessment {
		refs := []string{ref, RefCAP88, RefCAP84}
		fix := "Upgrade to " + name + " " + first + " or later."
		switch {
		case !v.Less(firstV):
			return Assessment{LedgerXDR: Yes, MuxedContract: Yes, References: refs,
				Basis: first + " added Protocol 30 XDR and the W muxed-contract strkey"}
		case v.IsPrerelease() && v.Major == firstV.Major:
			return Assessment{LedgerXDR: Unknown, MuxedContract: Unknown, References: refs,
				Basis: "pre-release of " + first + "; its Protocol 30 support was not verified", Remediation: fix}
		}
		return Assessment{LedgerXDR: No, MuxedContract: No, References: refs,
			Basis:       project + " releases before " + first + " lack the CAP-88 ledger close-value XDR arms and the CAP-84 W strkey, so they cannot decode ledger headers closed after the upgrade",
			Remediation: fix}
	}
}
