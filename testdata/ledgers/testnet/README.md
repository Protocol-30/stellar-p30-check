# Real Testnet ledger headers (issue #10)

Each `.header.xdr.b64` file is the `header_xdr` field (a base64 XDR
`LedgerHeader`) of one Stellar Testnet ledger, fetched once by hand from
Horizon on 2026-12-23. The scanner and its tests never fetch anything;
these files are read offline by `internal/rules/realledger_test.go`.

| File | Ledger | Closed at (UTC) | Header version | StellarValue arm | Fetched from |
|------|--------|-----------------|----------------|------------------|--------------|
| ledger-5540312.header.xdr.b64 | 5,540,312 | 2026-11-03 17:00:00 | 29 | `STELLAR_VALUE_SIGNED` (1) | https://horizon-testnet.stellar.org/ledgers/5540312 |
| ledger-5540313.header.xdr.b64 | 5,540,313 (the upgrade ledger) | 2026-11-03 17:00:05 | 30 | `STELLAR_VALUE_SIGNED` (1), carries the protocol upgrade | https://horizon-testnet.stellar.org/ledgers/5540313 |
| ledger-5540314.header.xdr.b64 | 5,540,314 (first ledger after the upgrade) | 2026-11-03 17:00:10 | 30 | `STELLAR_VALUE_SIGNED_MS` (3) | https://horizon-testnet.stellar.org/ledgers/5540314 |
| ledger-6401940.header.xdr.b64 | 6,401,940 | 2026-12-23 13:42:38 | 30 | `STELLAR_VALUE_SIGNED_MS` (3) | https://horizon-testnet.stellar.org/ledgers/6401940 |

Ledger hashes as Horizon reported them:

- 5540312: `966aabcba275604dab2aec53e55322698e4a12cba6567247a4a8ddfc3460659e`
- 5540313: `c4535ccebca623d8c0b032869dd4f23b0e97f48979e5543bd17ba5af2015e742`
- 5540314: `02e10c8cf3345ce0001fd0cce72e55ccb6e18317ed543a725627e102fd6d337c`
- 6401940: `efd095dea7c0cea96f9ebae57de8fce8a3735bf7fced28669b08ddcee376a4b4`

To fetch one again: `curl -s https://horizon-testnet.stellar.org/ledgers/5540314 | jq -r .header_xdr`.
