# Public-01 RC3 explorer

## Deploy the published image

Follow the [English Docker upgrade procedure for the running devnet](https://github.com/alt-research/eth2030/blob/9ea030b28fdaaefa2c89749ce24d3d3deebeaad2/docs/operations/public01-dora-upgrade.en.md). The [GAR workflow](https://github.com/alt-research/dora/actions/runs/51302381231) published and pulled back the Linux amd64 image for `pq8288-devnet-20261223-rc3.1` at commit `1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac`.

Use the private Dora image path with digest `sha256:ca879cc3843b976492685861e0ec4a519522d75c94e830a32c55012197ffb62e`. The candidate binds to `127.0.0.1:18082` and uses independent storage. The source-build instructions below remain available for development and troubleshooting.

RC3.1 includes [#15](https://github.com/alt-research/dora/pull/15) and [#16](https://github.com/alt-research/dora/pull/16). The RPC indexer now checks public Frame IDs using the pinned P0 envelope and retains ordinary transaction mismatch warnings. Keep RC3 on port 18081 available for rollback. Compare two fresh finalized Sender batches with the candidate index before switching the explorer proxy. The [Lane 1 check](https://github.com/alt-research/eth2030/blob/9ea030b28fdaaefa2c89749ce24d3d3deebeaad2/docs/operations/public01-dora-upgrade.en.md#8-verify-gpu-lane-1-independently) uses the public readiness proof without signing or submitting transactions.

## Scope

This build starts from `alt-research/dora:eth2030` at `e949b505`. It includes the GAR workflow through `b02e18aa`, the upstream slot-arrival API from [#944](https://github.com/ethpandaops/dora/pull/944) and updated Hoodi names through upstream `7e32356a`. Head vote accounting was already present. This is a selective update. Upstream Hegota's other proof encoding, client dependency changes and FOCIL removal are excluded to preserve the existing profiles. The client gitlinks remain `79989d25` and `10a1cbd1`.

Public-01 uses Lighthouse Gloas with BLS signatures and the ETH2030 v6 EL proof. Check all configured beacon nodes against Lighthouse `61e72a585` via `GET /eth/v1/config/spec`.

| Field | Required value |
| --- | --- |
| CONSENSUS_PROFILE | eth2030-8288-p0-v6 |
| GLOAS_FORK_VERSION | 0x82880006 |
| GLOAS_FORK_EPOCH | 0 |
| DEPOSIT_CHAIN_ID and DEPOSIT_NETWORK_ID | 8288002 |
| Heze, EIP-7805, EIP-8483 and PQ fork epochs | absent or FAR_FUTURE_EPOCH |

Check the EL chain ID and genesis hash `0x877c98ab8270e784505e0b135bba22b1d0db6b12bdd31f3054c18a7e26fecffd` independently. The EL verifier source is `c61a17c4349fc810cb3715cf6d7ae71a871da365` and the guest is `8d75bdc7762686b7002339e5d941c786cbd65e541e48b97baf396225b915d87d`. Dora checks commitments. The EL verifies aggregate signatures.

## Run an independent explorer

Use separate database files and a fresh cache namespace for public-01. Do not point a prior explorer binary at the RC3 envelope records. Keep the existing SDK022 explorer and data directory separate. No validator, sender, signing material, Engine JWT or GPU service access is needed.

```sh
git submodule update --init --recursive
(cd ui-package && npm ci && npm run build)
go build -mod=readonly -o ./bin/dora-explorer ./cmd/dora-explorer
```

Start with [the default config](../config/default.config.yml). Set the following keys in a separate file. The loopback examples assume private access to the client's existing read endpoints. Substitute the actual client URLs or local tunnel ports. Keep the Beacon API private.

```yaml
chain:
  displayName: "ETH2030 public-01"
server:
  host: "127.0.0.1"
  port: "8080"
beaconapi:
  endpoints:
    - name: lighthouse
      url: "http://127.0.0.1:5052"
executionapi:
  endpoints:
    - name: eth2030
      url: "http://127.0.0.1:8545"
executionIndexer:
  enabled: true
database:
  engine: sqlite
  sqlite:
    file: "./public-01.sqlite"
blockDb:
  engine: pebble
  pebble:
    path: "./public-01.peb"
```

Run `./bin/dora-explorer --config ./public-01.yaml`. Use the same explorer files on subsequent starts. The public JSON-RPC gateway alone cannot supply the Lighthouse envelopes. Block retention begins with available history. A 404 on a late envelope can be retried.

## Inspect a block

1. Check `/pqc` and select a beacon root. `/api/v1/slot/{slotOrHash}/arrival` returns slot timing observations when available.
2. Open `/slot/{beaconRoot}/pqc?format=json`. Match the root, parent, slot, builder and execution hash with the Gloas bid and the signed envelope from `/eth/v1/beacon/execution_payload_envelopes/{beaconRoot}`. The payload contains `dependency_proof`. Its SSZ field adds a four-byte offset even for an empty proof.
3. Confirm the EL header by hash, its canonical number mapping and the independent transaction trie. The EL block RLP excludes proof bytes. The signed envelope includes them. Mode 3 carries an inline proof. Mode 5 carries 90-byte dependencies. Repeated declarations contribute once to the sorted union. The displayed byte delta is 5,646 times unique claims minus actual proof bytes. A negative number indicates overhead. This comparison excludes transaction framing and transport.
4. The optional ETH2030 method `eth_getBlockAggregation8288` accepts `[executionHash,false]` for cross-checks. Older ELs can still provide the required header. A missing summary stays unavailable. A contradictory summary prevents counting the block and downloading the aggregate. Never infer a proof from its hash.
5. Inspect `/tx/{transactionHash}`, `/slot/{beaconRoot}/pqc/tx/{index}` and `/slot/{beaconRoot}/pqc/proof`. A nonempty proof is downloadable only after binding it to the header. A late or missing envelope is distinct from a retained empty ByteList.

## Regression evidence on 2026-12-23 UTC

The three [public RPC samples](../pqc/testdata/rc3/) use public-01 heights 11607, 11951 and 14423. We reconstructed all 48 Mode 5 plus Mode 1 transaction wires from RPC fields and checked IDs, full-key dependency unions, transaction roots and header identities. The first transaction and receipt from 11607 also exercise indexing, nested gas budgets and frame outcomes. The original RPC size was 792 bytes per block. ETH2030 replay produced 3,249 bytes in both RPC transaction modes. The final sample was taken at 05:25 UTC. Its tagged lookup omitted the body on the unchanged EL. The height and hash queries agreed with the receipt list.

The seven-case fixture and 167,632-byte proof come from ETH2030 `pkg/research/public8288/fixtures`. They cover mixed Mode 3 and Mode 5, 19 dependency occurrences and 16 unique claims. The mixed export test constructs a synthetic header and checks proof tampering. No live proof was substituted. Only proof commitments were available via the deployed RPC. Client SSH timed out, so validation against a live Lighthouse envelope and the newly built EL endpoint remains pending.

```sh
go test -mod=readonly ./...
go test -mod=readonly -race ./pqc ./clients/consensus/... ./clients/execution/rpc \
  ./indexer/beacon ./indexer/execution/txindexer ./services ./handlers \
  ./handlers/api ./handlers/middleware ./templates ./utils
go vet -mod=readonly ./...
uv run --with rlp --with 'eth-hash[pycryptodome]' python -m unittest discover -s tools -p 'test_pqc_*.py'
uv run --with pyyaml python .github/scripts/test_gar_image.py
```

## Read-only public-01 comparison

PR #14 adds an opt-in test against a running client pair. Supply the private Beacon REST URL and the EL JSON-RPC URL through existing local listeners or SSH tunnels. Example ports below are local forwards. The test does not use Engine credentials, alter the chain or submit transactions.

```sh
DORA_RC3_BEACON_URL=http://127.0.0.1:5052 \
DORA_RC3_EL_URL=http://127.0.0.1:8545 \
DORA_RC3_SLOT=15711 \
go test -mod=readonly -count=1 -v ./services -run '^TestPublic01LiveEnvelope$'
```

Run against both client pairs for the same retained nonempty finalized slot. Compare the logged beacon root, execution hash, RLP size, transaction and unique claim counts, proof length and hash. The test checks both genesis identities, finality, the canonical header, the bid and the signed envelope. It compares the JSON projection with Lighthouse's original SSZ bytes, including the signature. Block export recomputes the transaction trie, transaction IDs, withdrawals root and proof commitments. The summary may be unavailable on the original EL with error -32601. When present, it must agree. This check does not independently verify BLS or run the v6 signature verifier.

On 2026-12-23 at 06:51 UTC, the public gateway returned 16 successful transactions at slot 15711 with execution hash `0x7069c7a7eea0b11c8eeb38239836caa4460584b991f7e8de03560b82cf55e92d` and proof commitment `0x9dd5e2ba90cb9e2643761003161a8377d956d07f8a20e31557531bf8af43dc11`. It returned -32601 for the summary. The live test requires Beacon access and skips when no endpoints or slot are set. The always-on test `TestPublic8288PinnedEnvelopeReplay` uses a controlled HTTP response and the pinned proof. It exercises JSON, SSZ and analysis without making a live network claim.
