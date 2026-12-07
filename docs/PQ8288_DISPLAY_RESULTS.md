# PQC / EIP-8288 display acceptance

Source starts from merged eth2030/5cb90fbe. Both beacon-client submodule pins are
unchanged. The complete independent network is retained; no validator signing
material is copied into Dora.

## Local checks

- Real production UI: `npm ci`, `npm run build` pass. Existing dependency and
  bundle-size warnings remain; no dependency lockfile is changed.
- Full Go race suite passes; targeted normal/race analysis, services, handlers
  and execution RPC suites pass. Final normal suite and native build are tracked
  to completion before publication.
- `go vet ./...`, exact CI `staticcheck@latest` and unchanged `make api-docs` pass.
- Actual159,920-byte aggregate and full-inline public fixtures reconstruct the
  original accepted25-field headers, public claims and shared transaction IDs.
- Changed proof/dependency/header/transaction-root/bid fields, missing proof,
  unknown profiles and malformed wire do not render a successful binding.
- Parent/current request separation, deferred envelopes, orphan provenance,
  row/concurrency limits, cursor validation and template escaping are covered.
- Optional readiness tests require GET, correct path and authentication; reject
  redirects, oversized documents/tokens, missing credentials and wrong identities.
  Public errors and DTOs do not contain tokens, upstream bodies, endpoints or paths.

## Real retained-network and browser acceptance

Pending the qualified native source image deployment and public evidence audit.
The explorer data folder is backed up in full after stopping only Dora normally.
EL, CL and validator services continue unchanged. This section will record exact
image/source identity, transaction/proof inventory, backup integrity and browser
artifacts after verification, rather than estimating success from unit tests.
