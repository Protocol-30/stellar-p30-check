# The merge gate

Every pull request into `main`, from anyone, has to pass the same five
checks. They are listed in [`.github/merge-gate.json`](../.github/merge-gate.json).

| Check | What it proves |
|---|---|
| `malware-scan` | No known supply-chain indicators, no process spawning or encoded payloads, no ClamAV hit, and no change to the scanner or its allowlist without a maintainer. |
| `ci` | Every job in the test matrix (Go stable and oldstable on Linux and macOS: gofmt, vet, tests, race tests, build), the release snapshot build and the malware scan succeeded. |
| `lint` | gofmt, `go vet`, a tidy and verified `go.mod`, staticcheck and govulncheck are clean. |
| `self-check` | The scanner keeps its own promises: reports on the fixtures are byte-for-byte repeatable, matchers stay linear on hostile input, and it reports nothing high on its own source. |
| `auto-merge` | A maintainer approved the pull request's latest commit, and the four checks above are green on it. |

The `auto-merge` check is set by [`scripts/merge_gate.py`](../scripts/merge_gate.py),
which [`merge-gate.yml`](../.github/workflows/merge-gate.yml) runs from `main`.
It never checks out or runs a pull request's own code, so a pull request
cannot change how it is judged.

## How a pull request gets merged

1. The contributor opens the pull request. As soon as `ci` starts on it, a
   few seconds after each push, `auto-merge` shows as pending: "Waiting for
   @ciscokwiz to approve <commit>".
2. A maintainer approves **the latest commit**, in either of two ways:
   - **Files changed → Review changes → Approve → Submit review**.
   - Or a comment that is just `/approve`. It covers the commit that was
     latest when you posted it, so post it after the last push; if the gate
     has not yet marked that push as waiting, post it again.
   - Or `/approve <first 7 characters of the latest commit>`, which names
     the commit outright.

   A comment is the way to approve a pull request opened from the
   maintainer's own account, which GitHub does not let its author approve.
3. Once the other four checks are green on that commit, the gate sets
   `auto-merge` to green and merges with a merge commit. A comment approval
   is picked up at once; a review within about 10 minutes.

A push after the approval needs a new approval. A maintainer's "Request
changes" review blocks the merge until they approve.

The gate never merges a pull request that changes `.github/workflows/`,
because GitHub does not let the Actions token write workflow files. When
such a pull request is approved and green, `auto-merge` says so and a
maintainer merges it by hand. A pull request that touches
`scripts/malware_scan.py` or `security/` fails `malware-scan` on purpose and
needs the same hand review.

## Turning it on

The `main protection` ruleset requires `malware-scan`, `ci`, `lint`,
`self-check` and `auto-merge` (`ci` already covers the test matrix and the
release build).

## When the gate runs

The gate runs when `ci` is requested for a commit and when it completes, on
an `/approve` comment, every 10 minutes (for Approve reviews), and by hand
from the Actions tab. It does not use `pull_request_target`: since
2 December 2026 GitHub blocks that event by default in public repositories,
and a workflow that uses it fails to start.
