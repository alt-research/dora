# PQC / EIP-8288 display acceptance

Runtime source: `b3f71097fcc27b3c19caad50aaaa2c47263e55d5`.
Native ARM64 image:
`sha256:34421c76128bf1d7e2982f7591f8f490ab83660ec3a96c3aef985bf4926b16f8`.
Both original beacon-client submodule pins and all preexisting root fixtures
are unchanged. The source starts from mergedeth2030/5cb90fbe.

## Live public evidence

| Independent deployment | Port | Canonical aggregate blocks | Inline blocks | Accessible canonical transactions | Losing payloads retained |
| --- | --- | --- | --- | --- | --- |
| Current128-validator PQC/8288 network |49080|57|2|144|10|
| Preserved previous network |50080|67|0|144|0|

The independent [public audit](evidence/pqc-display/independent.json) and
[retained-network audit](evidence/pqc-display/retained.json) compare the complete
small-campaign inventory with frozen original transactions and accepted payloads.
They independently check25-field headers, actual opaque transaction MPT roots,
shared private signing-hash identities, exact public claims/dependency digests,
proof/wire download bytes and all288 canonical transaction pages. All3 EL peers
agree on the canonical number/hash mappings. They do not rerun the SDK verifier:
the bytes and commitments match the previously accepted genuine EL proofs.

Actual inspection found two bugs and fixed their display paths. Canonical
beacon blocks can reveal losing EL payloads: counting their69 rows as canonical
aggregates produced67 instead of57. Five retained payload flags disagree with
current EL mapping; they are preserved and explicitly distinguished. Default
transaction selection also trusted those flags and used UID low bits as filtered
slice indexes. Exact UID matching, confirmed canonical receipts and a versioned
transaction cache now select the correct inclusion without overriding an
explicitly selected orphan or changing historical SQL rows.

The old explorer already had137 distinct relational transaction rows before
this upgrade. Those rows remain intact; all144 actual pages and their retained
proof links pass through the existing blockdb/EL fallback. No database was erased,
replaced or padded to make the inventory appear complete.

## Preservation and node health

Complete stopped-explorer SQLite/Pebble backups were byte-compared and passed
SQLite integrity. The final deployments retained91 files /463,223,836bytes on
the new network and364 files /2,888,500,618bytes on the older network. Every
other container identity/start timestamp remained identical across each Dora
replacement. Receipts are in [qualification.json](evidence/pqc-display/qualification.json).

An earlier unbounded image compile on the8GiB live VM caused a genuine cl-2 OOM.
The original unchanged CL container was restarted with its retained data and
configuration; no genesis, keys or signing history was reinitialized. Go image
builds now limit parallelism to2 with a768MiB soft heap budget. The subsequent
full native build passed24 live health samples with no failed node, and both
networks regained common finalized roots with all3 CLs execution-verified.
This is a soft budget; an isolated builder remains preferable for live rebuilds.

## Checks and browser inspection

- Full uncached normal and race Go suites, affected inclusion/receipt race
  regressions, vet, exact CI staticcheck@latest and native builds pass.
- Real `npm ci` / production webpack assets and native source Docker build pass;
  existing dependency/bundle warnings remain and the lockfile is unchanged.
- API generation leaves the original API documentation unchanged.
- Genuine public aggregate/inline fixtures preserve accepted25-field header
  hashes and private shared transaction IDs. Corruption, missing material,
  unsupported profiles and mismatched bid/header/wire roots cannot render success.
- Current/parent request separation, deferred envelopes, orphan provenance,
  sparse UIDs, canonical receipt/reorg validation, bounded reads, cursor limits,
  template escaping and server-only read-only readiness are covered.
- Real browser inspection verifies desktop/mobile layouts, the actual theme
  control, aggregate and inline blocks, public CL evidence and lifecycle requests.
  The390px mobile page has390px document width, with no horizontal overflow.
  Browser console:0 errors /0 warnings at inspection.
- Existing EIP-8025, Heze/FOCIL and Frame functionality, tests and old source
  schemas remain present. No test skip or altered expected root is introduced.

Local screenshots are under `output/playwright/`; those generated browser files
are intentionally excluded from source commits. Final source CI and merge status
are recorded on the English pull requests rather than inferred from screenshots.
