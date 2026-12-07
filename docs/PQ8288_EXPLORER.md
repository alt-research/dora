# Independent PQC / EIP-8288 explorer

This explorer targets our independently generated private network. The EL, CL,
validator clients, external signature aggregation service and genesis procedure
are documented in [EL PR194](https://github.com/alt-research/eth2030/pull/194).
No connection to an external devnet is required.

## What is displayed

- `/pqc`: cursor-paginated canonical nonempty payload inventory, actual proof
  byte counts, distinct block claims, inline witness blocks and data availability.
  Counters describe distinct canonical EL payloads represented in the displayed
  page of at most100 beacon rows, not all history. Losing revealed payloads
  remain separately visible. Transaction inclusion selection matches exact sparse UIDs and a confirmed
  canonical receipt mapping; the v2 transaction cache key prevents stale
  pre-upgrade selections from surviving in persistent frontend caches.
  Canonical EL membership is checked with a configured
  node's number→hash mapping; beacon finality and old index metadata alone are
  insufficient. Envelope beacon-root binding is checked before using its material.
- `/slot/{indexed-slot-or-root}/pqc`: retained envelope evidence, canonical/orphan
  and finality state, transaction PROOF declarations, resolved signing messages,
  SPHINCS+ keys, exact retained wire downloads and aggregate proof downloads.
- The same URL with `?format=json` returns public structured evidence. It never
  includes authentication credentials, private keys or signer histories.
- The selected transaction inclusion links to its own block proof. An explicitly
  selected orphan uses that orphan's root, rather than a different canonical proof.
- CL evidence is separate: actual XMSS proposer signature size/hash/leaf index,
  VRF leaf and branch size, attestation aggregate proof size/hash and attestation
  container count. Validator pages retain public XMSS keys and VRF roots.
- PQ preregistration and exit requests emitted by the current payload are
  distinguished from parent payload requests carried by the beacon block. A
  preregistration does not imply active validator status; an exit request does
  not establish eligibility or a completed exit.
- Existing EIP-8025 execution proof verification, Heze/FOCIL history, native Frame
  display, SQL late-envelope repairs and old client pins are preserved.

Dora independently derives the private statement, hashes the proof, rebuilds the
unchanged25-field header and verifies the actual opaque transaction MPT root.
The `match` label means these **hash bindings** match the configured EL header
and retained envelope/bid identities. Dora does not run the SDK signature verifier.
Missing material or unsupported display decoding is not an invalid consensus
verdict. A remote prover's successful response is not accepted as chain evidence.

At the accepted three-claim batch size, the real aggregate is159,920 bytes,
while declared original signature material is23,220 bytes. The page reports
both quantities without claiming total wire compression. Pruned original
signatures cannot be recovered from an aggregate; wire downloads preserve their
actual retained full or stripped representation.

## Profile and specification boundaries

The exact selected profile is `pq8288-87000095-sighash-v1`. The private network
uses mode3 PROOF, a shared full/stripped signature-hash transaction ID and Keccak
of sorted unique message/key pairs for the block dependency commitment. Its
qualified SDK0.19.2 source is `17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b`.

The current [EIP-8288 draft](https://eips.ethereum.org/EIPS/eip-8288) uses a newer
mode5 format and circuit dependency digest. It also specifies recursive mempool
wrappers, which are outside this frozen private wire profile. The display does
not infer support for another profile from a numeric transaction type or mode.
The reviewed EIP source is commit7188434ff8a816c192663fb8b150ae344ad52fa3,
SHA-2566f7a3361e74d349f80d39d420b1a31132b6f2231b4bc3f88ce1d85e03312365e.

Private wire derivation follows EL `FrameTx.proof12714SigningHash`,
`pq8288.AggregateTransactions` and its block dependency/header bindings. CL
request provenance follows the pinned current-profile `ExecutionPayloadEnvelope`
and `ParentExecutionRequests` types. Read-only spec/reference trees are unchanged.

## Build and deploy on our existing network

Initialize both preserved client modules and build real UI assets:

```bash
git submodule update --init --recursive
cd ui-package
npm ci
npm run build
cd ..
env -u GOROOT go test ./...
env -u GOROOT go test -race ./...
env -u GOROOT go vet ./...
env -u GOROOT make build
```

Docker Go builds use2 workers and a768MiB soft heap budget. Prefer an isolated
build daemon when rebuilding beside live nodes; the budget is not a cgroup hard
limit. A prior unbounded compile caused one CL OOM and is recorded in the
acceptance evidence. The subsequent bounded build kept every sampled node
execution-verified.

Build the source image with the source commit recorded:

```bash
docker build --build-arg SOURCE_REVISION="$(git rev-parse HEAD)" \
  -t dora:pq8288-explorer .
docker image inspect dora:pq8288-explorer \
  --format '{{.Id}} {{index .Config.Labels "org.opencontainers.image.revision"}}'
```

Before replacing an existing explorer, stop **only Dora**, allowing its SIGINT
handler to close SQLite and Pebble normally. Back up the complete explorer data
folder, including SQLite sidecars and every Pebble file. Verify the backup before
changing the image. Keep the source database and all EL/CL/VC services and keys.
Never read or repair a live Linux-VM SQLite rollback journal from the host.

Use the immutable image digest in the Dora compose service, retain its existing
`/data` mount and configured CL/EL endpoints, and start only that service. Check
startup logs for errors and confirm the full historical transaction inventory
has not changed. No database migration or reindex is required for these views.

## Optional aggregation service readiness

The aggregation service itself remains mandatory for the complete independent
network. This **optional explorer telemetry** uses its authenticated readiness
endpoint only and never submits a proving job. Add to the server's Dora YAML:

```yaml
pqc:
  aggregatorURL: http://pq-aggregator:8388
  tokenFile: /run/pq-aggregator.token
  workerSHA256: c4c53db2c5ab10acfc3e67fc38125c04b3e95b60ba1e9471a2c24cfaf0f7032a
```

Mount the existing aggregation token file read-only at that exact container
path. Read the expected worker hash from the qualified deployment receipt when
using another build; do not accept an arbitrary live worker identity. Do not
put the token in a URL, browser JavaScript, command line or public configuration.
Do not mount validator key directories or signing/recovery databases.

The browser sees only a bounded server-side readiness sample: configured state,
protocol/SDK/worker identity, active/capacity and requested/completed/failed
process counters. Redirects are refused and credentials, endpoint URLs, upstream
response bodies and filesystem paths are omitted from public errors. Samples
are cached15seconds; unavailable telemetry does not hide chain history.
Counters reset on process restart, so zero process completions can coexist with
many historical on-chain aggregates.

## Verify the display

For the local128-validator acceptance network, Dora listens on49080. Preserve a
different deployment's configured port. Every verification below is read-only:

```bash
curl --fail --silent http://127.0.0.1:49080/pqc -o /tmp/pq-overview.html
# Select an actual listed slot/root from the inventory, rather than assuming a
# fixed slot on a newly generated independent network.
PQ_DEMO_SLOT=123
curl --fail --silent \
  "http://127.0.0.1:49080/slot/${PQ_DEMO_SLOT}/pqc?format=json" \
  -o /tmp/pq-block-evidence.json
python3 - <<'PY'
import json
p = json.load(open('/tmp/pq-block-evidence.json'))
assert p['payload_available']
assert p['aggregation']['status'] in ('aggregate', 'inline', 'no_dependencies')
assert p['commitments']['status'] == 'match'
print(p['slot'], p['aggregation']['status'], p['aggregation']['proof_bytes'])
PY
```

On an aggregate block, download `/slot/{root}/pqc/proof`; its size and Keccak
must equal the evidence JSON. On an inline block, that download must return404.
Download a transaction using its actual payload index, not its position in the
filtered declaration table. Compare bytes with the retained payload wire and
confirm full/stripped forms share the existing private transaction ID.

Open the homepage, PQC inventory, an aggregate block, an inline block, a PQ
transaction and its validator link in a real browser. Inspect desktop and mobile
layouts and the dark theme. Check that hash mismatch/unavailable states do not
render success, request sources remain distinct, original signature material
is not described as recovered, and no token appears in public HTML/JSON or
browser requests. See `PQ8288_DISPLAY_RESULTS.md` for this revision's acceptance.

## Reproduce the public evidence audit

Use the existing qualified EL devnet Python virtualenv (its pinned requirements
include RLP, Keccak and the independent transaction trie). Run
`tools/pqc_display_audit.py --help`, then supply `--dora`, one `--rpc` per EL,
`--campaign`, `--el-source` and `--output`. The audit compares actual retained
envelopes, frozen transactions, original25-field headers, independent MPT/claim
roots, proof/wire downloads, all canonical transaction pages and peer mappings.
It never requests a proof job or accesses validator keys/recovery histories.
Its proof hash comparisons carry forward the identical previously accepted EL
proof bytes; they do not claim a new SDK cryptographic verification run.
