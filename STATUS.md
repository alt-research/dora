## Public-01 GAR RC3.1 published

[Run 51302381231](https://github.com/alt-research/dora/actions/runs/51302381231) built and smoke-tested `1a2aaec97e41c96982326a8e1ad427c7e0f6c0ac`. The three pushes and the pull by digest matched `sha256:ca879cc3843b976492685861e0ec4a519522d75c94e830a32c55012197ffb62e`. Revision and public v6 profile label checks passed. Use the [RC3.1 deployment guide](https://github.com/alt-research/eth2030/blob/9ea030b28fdaaefa2c89749ce24d3d3deebeaad2/docs/operations/public01-dora-upgrade.en.md). No live service was restarted or replaced.

## Public-01 GAR RC3 published

[The tag workflow](https://github.com/alt-research/dora/actions/runs/51281987609) successfully pushed all three tags and pulled `sha256:367acce1382d3ff1cca17488522b5659110cf360e7bbb5b0dcebfe72c82cd652`. The Linux amd64 CLI smoke test and revision and profile checks passed. The tagged checkout passed 27 Go test packages, the UI build with 58 warnings and the pinned proof replay. The live Lighthouse comparison remains pending deployment. See the [operator instructions](https://github.com/alt-research/eth2030/blob/4afc6e5e479e177238c057abf496c277163a0ce5/docs/operations/public01-dora-upgrade.en.md).

## Public-01 GAR RC3 candidate

The release branch starts at the merged PR #14 revision `e537af0e`. No explorer code or client pins changed. The workflow uses the checked-out codec for its image metadata. All seven workflow checks passed locally. Registry verification is recorded separately after publication.

# Public-01 RC3 explorer (2026-12-23)

PR #14 review bound the Gloas bid to the parent identities, gas limit, randomness and execution requests root. A controlled HTTP and SSZ replay with the P0 proof passed. The opt-in live comparison remains pending access to Lighthouse. The review also regenerated the Swagger authentication schema with swag v1.16.3. The full Go race suite, staticcheck and seven theme checks passed. The public RPC returned 16 full transactions and receipts for finalized height 15711 by number, but denied the new proof method with -32601.

[Deployment notes and evidence](docs/PUBLIC8288_RC3.md) cover the BLS Lighthouse adapter, Mode 3 and Mode 5 views, the upstream arrival API and the separate v6 proof. Go tests passed in all 27 packages with tests, with race coverage in 13 packages. Vet, the explorer build, 11 Python display regressions and six GAR checks passed. Webpack completed with 58 warnings. The UI package has no JavaScript test suite. Rendered Go template tests cover both public and historical pages.

Public RPC replay covers three finalized samples and 48 transaction IDs. The signed envelope and proof were tested with controlled inputs. No live client deployment or validator operation was performed.

# Cloud RC2 published and deployed

The public annotated source tag `pq8288-devnet-20261209-rc2` resolves to85ab9f5c.
Its exact source-bound image is deployed on the independent native network.
The final222 explorer probes have no transport/JSON/template errors; all18
native overviews render the actual8-slot preset and an explicitly unindexed
settlement statement. Genesis and missed-slot controls pass. Exact historical
PTC seats,20 original transaction identities and71 original downloads are retained.
All391 affected race test events and affected vet pass; no roots or vectors
change. Fresh remote recursive checkout retrieves both exact client gitlinks.

The matching EL cloud manifest contains service roles, source pins, a60-file
scoped script/config SHA256 inventory and remaining gates. Whole-network,
cloud-host and exact-head hosted-CI acceptance are separate and still required.
The source tag remains fixed; this status-only follow-up does not move it.

---

# Native slot quorum display correction

The actual browser audit found a generic slot overview reporting0% / Below quorum
from unpopulated historical payment-weight columns on a native PQ block. The
same block's retained original PTC messages cover all8 exact committee seats.
Native slot models now leave unindexed payment data null, and the overview links
to same-slot retained observations with an explicit unavailable settlement
statement. Legacy payment behavior remains intact. The epoch tooltip uses the
actual slots-per-epoch preset instead of a hard-coded32.

The regression renders both actual native and legacy overview branches and
checks the JSON boundary. All391 affected-package race test events pass with
zero skips/failures. The prior repaired live deployment already passes382 EL and
50 Engine requests,222 explorer surface probes, all18 nonempty native blocks and
71 unchanged original downloads. This additional overview correction still
requires its own shipping build and live verification before RC2 publication.

---

# December9 native RPC and presentation audit

Actual rendered mode5 transaction frames, gas, value and fees agree with EL RPC.
The PQC overview still described private mode3 as the current mechanism, and
historical PTC pages lacked exact membership although the CL retained it.
The overview now describes native mode5 and inline PROOF separately while keeping
historical mode3 support. An exact requested block header/state/slot RPC path
recovers native PTC seats, including repeated validator positions, without
substituting head or canonical duties for unavailable orphan data. Optimistic,
wrong-root/slot/size or malformed data remains unavailable. Signature shape is
only a schema check; it does not grant a cryptographic verification badge.

The four affected Go packages pass normal and race tests, and the real explorer
binary builds locally. New image deployment, original-data page/download audit
and browser acceptance remain pending at this commit. Existing crypto/root
fixtures and private modes are preserved; hosted CI remains required.

---

# Deferred payload indexer stability

The retained private PQ devnet exposed a panic in result logging at slot 5302.
`processElBlock` correctly defers an ePBS block whose execution payload has not
arrived, returning non-nil statistics with no timing samples. The result logger
indexed the first sample unconditionally and crashed the explorer before its
completion callback. Logging now tolerates missing samples while preserving
the existing payload retry and database behavior. A regression covers deferred,
failed, partial and complete results through the actual logging/completion path.

Validation passes: the full Go suite and the execution/client race suites; the
original unconditional timing access reproduces the panic in the new regression.
The Linux ARM64 image rebuilt from `ccd4e522b22591619f0ecde617cecef29fcce778`
now resumes the retained devnet database, serves HTTP 200 and indexes fresh
blocks with all 144 distinct historical PQ transactions intact. All 218 backup
files were verified and the SQLite integrity check passes. CI remains required
before formal review. No consensus rules, transaction roots or expected vectors
change.

---

# Current PQ explorer integration

The source starts from yq's eth2030 fork, fast-forwarded to its existing
feat/heze-inclusion-history branch at 12a0198f. The original submodule and
Frame/FOCIL/history implementations are preserved. Upstream PQ at 00c592f9 uses
the modern fork-agnostic client API, so integrating it requires an explicit
preservation review rather than replacing the fork wholesale.

The stock PQ image fails current fe2a31bd SSZ. Separately typed current views in
the native Go beacon client now round-trip real CL block/state SSZ and JSON,
matching the unchanged node-provided roots.

The upstream PQ merge now preserves the original legacy codec APIs, fork-specific
history database, raw view RPC and separate Heze history tab. PQ_PRESERVATION.md
maps the retained or replaced adapters to their maintained implementations.
Actual private Frame fee/receipt spellings have dedicated adapters and public
live-transaction regressions. The old SourceJSON and database restart tests pass.
All Go module tests, the frontend build and a native explorer binary build have
passed locally. The Docker image build and actual chain indexing remain pending.

Live indexing has now identified and fixed two independent failures: genesis
backfill attempted an all-zero parent RPC, and private payload envelopes carried
an additional bounded dependency proof absent from the historical schema. The
modern client is pinned to the separately reviewed private payload update;
actual signed envelope regression fixtures retain exact wire bytes and native
XMSS-authenticated roots. Historical client 79989d2 is unchanged.

All repository Go tests with the race detector, go vet, staticcheck, API document
generation and the frontend build pass locally. Recursive submodules are now
initialized in CI. Formatting checks cover this repository's tracked Go files;
each independent beacon-client dependency keeps its own unchanged checks. The
unused private committee mutex was removed; the original FOCIL cache API,
committee data type, history persistence and source codecs remain present.
Live image replacement, transaction indexing and hosted CI remain to be accepted.

PR #1 is merged into eth2030 at 449baebb. Continued live acceptance exposed
three more presentation/indexing defects. Slot upserts retained null execution
fields after a late envelope or repair scan; private nested gas limits were not
read and newer public pricing replaced the node's reported budget; a committed
bid without a revealed payload could be indexed as transaction inclusion.

The follow-up repairs execution fields without erasing already known values or
live metadata, excludes bid-only rows from transaction inclusion, and retains
orphaned revealed envelopes. Real multiwallet RPC/receipt fixtures check all six
frame limits, unchanged transaction ID, actual gas budget/use and nonce domain.
The original SQL fails the new database regression. Full module race tests, vet,
staticcheck and existing history/root fixtures pass with the fix. Exact private
wire bytes remain the copied RLP; confirmed matching RPC content supplies display
fields only under the exact approved private profile. Live rebuilding/reindexing
and hosted validation remain pending.

The fixed image repaired the original slot 84 row in place to execution block 5,
two transactions and the real header gas value. Its complete prior SQL/Pebble
data remain retained while a separate fresh explorer database reindexes the
same unchanged CL/EL chain. Browser acceptance now shows one actual canonical
inclusion, the real 5,067,690 gas budget and 44.97% use, all six frame limits and
the correct account nonce domain. The remaining private mode-3 label must say
PROOF (dependency authentication/HASCLAIM), while the newer public ASSERT label
stays unchanged outside the explicit private profile. A scoped rendering test
and affected race/vet/staticcheck checks cover that distinction.

## Independent private genesis epoch-zero precalculation

A fresh128-validator native PQ/8288 network reproduces an epoch0 precomputation
error looking up the nonexistent zero-root parent block. The genesis state had
already populated the correct128-validator statistics. Phase0 GENESIS_EPOCH and
get_previous_epoch define a saturated zero boundary, not a previous epoch-1.
Parent-based precalculation now leaves genesis-state statistics intact and
continues normal positive-epoch handling. A deterministic regression reproduces
the exact live error before the guard; unchanged fixture roots and all prior
PQ/Heze/FOCIL implementations are preserved. Full uncached normal/race suites, vet, native build, production UI build,
staticcheck@latest and unchanged API-doc generation pass. The actual source
image is deployed on the independent128-validator PQ network after a complete
SQLite/Pebble backup. Hosted exact-head checks and final full transaction
inventory remain required.

## Detailed PQC/8288 display iteration

The user requests an actual presentation-quality Dora iteration after the prior
work is complete. EL PR194 is published after all19 exact-head pre-submission
checks pass; CL34 and Dora4 are normally merged with identical qualified trees.
A new independent worktree starts from mergedeth2030/5cb90fbe. The display will
use real retained public data and distinguish signature-aggregation commitments,
consensus PQ information and service-reported observability. Existing proof,
Heze/FOCIL, native Frame transaction and history behavior must be preserved.
Implementation, tests and real browser acceptance are in progress.

The first read-only PQ analysis model is implemented and tested against public
fixtures from the actual accepted private chain:159,920-byte three-claim block
proof and a complete-inline block. It independently reconstructs the unchanged
25-field private header, exact claims and shared full/stripped transaction IDs.
Missing proof, malformed/unsupported wire, corruption and bounded presentation
rows are explicit; this model never claims to replace EL cryptographic validation.

The independent explorer views are implemented: homepage/navigation entry, a
bounded canonical payload inventory, detailed block evidence and transaction
inclusion links. Real profile-specific claims, exact retained wire/proof
downloads and independent25-field header/transaction-root bindings remain
separate from CL XMSS/VRF/attestation evidence and EIP-8025 verification.
Current and parent PQ lifecycle requests are labeled separately. Optional
authenticated readiness GET telemetry checks the configured SDK/worker identity
and distinguishes process counters from chain history; no secret enters public
models. Targeted race, malformed/missing/corrupt evidence, template escaping,
request provenance, bounded parallel reads and read-only HTTP telemetry tests
pass. Production UI builds; final full checks and real retained-network browser
acceptance are in progress. No SQL/schema or consensus changes are introduced.

The full uncached Go race suite, vet, exact CI staticcheck@latest and unchanged
API generation pass. Readiness telemetry is implemented and guarded by bounded
server-only credentials, exact identity checks and redirect refusal. All source
changes remain read-only with respect to chain/SQL/history data. Native image
and actual browser acceptance are the next gate.

Real retained-network acceptance found69 nonempty revealed payload rows behind
canonical beacon blocks, while only59 distinct payloads belong to the canonical
EL chain. Beacon finality and stored payload metadata are insufficient to infer
EL inclusion; some preserved metadata also disagrees with current number/hash
mapping. The new view now checks the configured EL's canonical number→hash
mapping independently, counts distinct canonical EL payloads and keeps losing
revealed payload evidence visible separately. Envelope beacon-root binding is
checked before claims or downloads are associated with a slot. All historical
SQL/Pebble data remain untouched; no root expectations change.

The public transaction-page audit found a second real display issue: default
inclusion selection trusted old payload flags and used a UID's low bits as an
index into a filtered block slice. The private view now confirms the receipt's
canonical execution mapping, matches exact sparse block UIDs and preserves an
explicitly selected orphan. Canonical beacon finality still cannot relabel a
losing EL payload. Tests cover stale flags, sparse/reordered inclusions, unknown
oracles, mismatched receipt identities and reorgs. The retained older network
already serves all144 real transaction pages through its existing retained/EL
fallback despite137 relational rows; no historical database is erased or padded.

A native Docker compile on the8GiB running-network VM overlapped the CL's live
memory usage and the kernel OOM-killed cl-2 (exit137). The unchanged original
container is restarted with its existing data/config; no genesis or signer
history is reinitialized. Future Docker builds now bound Go concurrency to2 and
set a768MiB soft heap budget, rather than inheriting the VM's build parallelism.
The next source image build must demonstrate that all live nodes remain healthy.

Final native sourceb3f71097 is deployed on both retained networks after complete
verified explorer backups. Every one of288 real transaction pages links to its
correct canonical PQ evidence. The new independent network has57 canonical
aggregate blocks,2 inline blocks,144 transactions and10 separately retained
losing payloads; the old network has67 canonical aggregates and144 accessible
transaction pages. Independent Python checks bind original25-field headers,
MPT wire roots, frozen transaction IDs, exact claims and proof/wire downloads
across all3 EL peers. Existing expected roots and both submodule pins are intact.

The bounded native Docker build passes with24 live health samples and no failed
node sample. Post-build both networks have common finalized roots and all3 CLs
execution-verified. Complete backup inventories and SQLite integrity pass; old
relational137-row inventory remains preserved and all144 transactions resolve
through the existing retained/EL path. Public evidence and run receipts are in
docs/evidence/pqc-display. Desktop, mobile and dark-theme browser inspection
covers the inventory, block material, consensus and lifecycle views. Final
source checks and English PR delivery remain the GitHub merge gate.

Visual iteration starts from merged eth2030/694f7adf in an isolated worktree.
The user requests an explorer closer to the ETH2030 website and suitable for
presentation. Use the site's actual indigo/lavender/teal palette, refine global
information density and the PQC view, and preserve existing cryptographic data,
status meaning, proof downloads, histories and consensus/transaction behavior.

The current eth2030.com neutral-violet palette is applied globally, including
light/dark surfaces, restrained semantic badges, accessible controls and the
header/search/wordmark. The PQC hero includes actual service readiness and
process counters above the inventory. Reader theme preferences are preserved;
auto resolves both system palettes and denied storage does not break paint.
Seven shipped-script behavior regressions pass. Isolated preview uses a copy
of a previously verified closed explorer backup, never a live signer/database.

The real preview shows the unchanged57 canonical aggregate blocks,2 inline
blocks and144 PQ transactions using the site's exact neutral-violet palette.
Global typography, borders and controls are refined; actual proof-byte grouping
is readable and service telemetry is visible in the first viewport. Theme
selection now returns keyboard focus to the actual interactive toggle. The
seven behavior tests are added to hosted checks; full Go race/vet/staticcheck
and unchanged API generation pass.

Desktop1440px and mobile390px inspection covers home, PQC, exact block evidence,
slot, transaction and validator routes; all six have no document overflow.
Search resolves slot363, mobile navigation opens/closes, and light/dark/system
preferences plus keyboard focus work in the actual browser. Homepage first paint
now uses the configured epoch length rather than a hardcoded32; a regression
covers8/32/64 without changing protocol data or any existing expected root.
Full normal/race suites, affected rendering race tests, vet, staticcheck, API
generation and all7 theme behavior tests pass. Both retained networks remain
execution-verified with common finalized roots before the image build.

Native production source edc7826c (image5fbd38ef) is deployed on both preserved
networks. Complete107-file and385-file closed SQLite/Pebble backups pass exact
inventory and integrity checks; all10/9 other services retain container IDs and
start times. Both unchanged public audits pass all288 transaction pages, original
headers/claims/wire/proofs/roots and three EL peer mappings. Canonical aggregate
counts remain57/67; independent inline count remains2. Thirty-five build/deploy
health samples pass, and both chains advance with verified execution and common
finalized roots. Production dark/light/mobile screenshots and scoped verification
receipts are retained in docs/evidence/explorer-design. Hosted final-head checks
and English PR/ordinary merge are the remaining delivery gate on GitHub.

Full data audit begins from merged eth2030/0f088bd2. The user requests an
independent check against the original8288 goals and every Dora page/data path,
not a restatement of previous screenshot acceptance. Existing original refs
remain untouched. Start with read-only live EL/CL/public pages, identify enabled
and unsupported features separately, and test real defects before changes.

Baseline read-only audits cover523 registered/parameterized GET requests per
network, including all128 validator details/APIs and144 transaction pages. Both
networks reproduce mixed JSON/HTML validator exports, padded XMSS API keys and
real32-byte key lookup panic. Disabled actions return500; epoch0 contradicts
its finalized checkpoint with an index-based justification verdict. Fixes retain
all existing client pins, index keys, proofs, histories and expected roots;
targeted race tests and key/disabled/template regressions pass. Native retained
aggregate positive/corrupt/changed-claim verification and browser tab/data audits
are in progress; do not promote these pending results to complete qualification.

Expanded audit finds further real display defects: EIP-7708 native ETH logs
were classified as an ERC-20 asset; lists used offered fee caps rather than
actual effective receipt prices; address/transaction rows trusted beacon
canonicality for EL inclusion; checkpoint epochs incorrectly finalized their
later blocks. Read-only public models now use bounded EL number/hash lookups,
exact receipt price fields and checkpoint roots. Original token/event/index
rows remain intact; native logs are excluded from ERC-20 read models and future
classification. Regression tests preserve genuine tokens and original stored
rows. Full target race suites pass without changing any expected root.
All124 canonical aggregate proofs (57+67) pass the genuine pinned SDK, and all
248 corrupt-proof/changed-claim attacks reject. No signing/proving jobs run.

Raw-download and warm-cache review reveals two additional PQ defects: a
fixed48-byte frontend cache vector pads32-byte XMSS keys after a cache hit,
and header JSON/SSZ exports use the96-byte legacy header signature. The real
nonzero cache round-trip fails before the fix, then passes for32/48-byte keys;
PQ exports now preserve the complete2404-byte XMSS signature and112-byte
header message. Legacy JSON/SSZ bytes remain identical in the new regression.
These follow-up fixes require a new qualified Dora image before final acceptance.

Final cross-page comparison found startup-only missing VRF roots persisted for
all ten minutes of the validator detail cache. The unchanged behavior fails a
five-second readiness retry regression; incomplete balances/VRF now expire in
five seconds, and absent PQ registry data is explicitly unavailable. Existing
complete PQ/BLS snapshots retain their normal TTL. Final image acceptance must
be repeated for this change; the67b34414 first-final receipt remains preserved.

Private download matrix reproduced six failures across both networks: the public
Frame decoder rejects the selected private six-field transactions, and stock
headers omit two private commitments. Profile-gated exports now bind the full
25-field header, exact opaque wire, shared transaction IDs, withdrawals and
dependency proof. Native block RLP retains four fields and keeps proof outside
the body. Frozen aggregate/inline fixture roots are unchanged; target race tests
pass. A new image and complete live export acceptance remain required.

Final private-devnet data audit fixes 13 explorer defects, preserving original
roots, private genesis, implementations, client pins and all historical rows.
The report records actual native 149 aggregate validations/298 rejection controls,
151 proposer signatures, 4 inline signatures and full 151 payload material parity.
Both networks complete final page/transaction/key/balance and live EL/CL
progression acceptance after the documented capacity incident and original-data
recovery. Old host-bind startup recovery remains a failed performance gate;
complete native 8288 mempool/FOCIL and eligible lifecycle acceptance remain open.
Full code hosted CI passes at 33c2e3c9. Final exact-head/PR CI and ordinary merge
remain GitHub delivery gates; do not claim full original8288 protocol completion.

Latest empty-block execution/header exports pass. Empty receipts without DXTX
still return explicit400 instead of an empty array; this remaining export
limitation is recorded separately from the retained nonempty workload.

Additional288 receipt/870 frame comparison passes payer, sender and execution
results. JSON names and top-level recipient differ: private EL reports null,
while Dora retains its preexisting normalized sender representation. Record
this contract difference explicitly; do not claim byte-for-byte receipt RPC parity.

2026-12-07: Fresh-genesis audit reproduced transaction overview cache staleness:
an overview requested before indexing retains an all-zero beacon root while a
fresh frames tab resolves the exact canonical PQ block. Cache TTL currently
reaches 30 minutes even before finality/indexing; this follow-up will bound
unresolved/unfinalized pages without changing roots or index history.

Cache recovery is locally qualified: all144 transaction evidence links,54
canonical payloads and the128-validator/144-fee cross-page audit pass after a
clean, fully backed-up Dora-only upgrade. Full Go race/vet,7 theme and5 audit
controls pass. Historical index hints remain distinct from actual EL mapping.
Hosted delivery is tracked on the PR; no roots or prior implementations change.

## Native SDK022 explorer continuation

EL functional provisioning and real wallet/genesis component acceptance are
complete; prover optimization is deferred by the user. This explorer still needs
1556-byte/PTC32/8 native schema and latest mode5/profile/service integration before
starting the complete new independent devnet. Preserve every existing2404/BLS
view, expected root, SDK/proof identity and ETH2030 presentation theme.

## Native PQ022 and latest EIP8288 explorer integration

Native1556-byte signatures and 780d3d1f SSZ views are separately typed in client
10a1cbd1. All52 unchanged independent native reference fixtures pass,44 shared
agnostic views and4 independent private envelope oracles agree byte-for-byte.
The HTTP APIs now retain real native headers and decode Beacon API JSON wrappers
with request-local spec snapshots. Old BLS/2404/private roots remain unchanged.
Typed explorer spec snapshots and PTC duty paths preserve the native8/32 size.

The explorer now explicitly selects native profiles, displays mode5 dependencies
and latest reserved/keyed PROOF witness-bound identities, and reconstructs the
SDK022 key/message dependency digest. Independent unchanged8141/8288 transaction
vectors and a separate immutable encoding-only private header oracle pass.
Raw proof/transaction/header/block downloads retain the actual wire. Native
mode4 ASSERT rollback is distinguished from PROOF3 and dependency5 through both
stored indexing and page receipt presentation. Empty signatures expose no leaf;
actual proposer/bid/envelope leaves come only from retained signature bytes.
The existing ETH2030 theme is retained. New service telemetry checks authenticated
IPC3/proof5/SDK022/profile/worker/header/VK identity, including exact key length;
readiness never submits a proving job or exposes credentials.

Full normal/race suites each pass355 cases, with the3 original external-fixture
opt-ins reported separately. Final affected race140 passes after the last
receipt/strict-identity fixes; full vet/staticcheck, theme/read-only audit, API
generation, production UI and host builds pass. See docs/reviews/native-pq022.
These are component results: exact source-bound Docker shipping, actual new
independent network/pages, finality and hosted CI remain mandatory gates.
The user's prover optimization deferral remains in effect.

## Native Dora shipping identity verified

Production image eth2030dora:native-7d3b78184b25 is built from the clean7d3b7818
archive with both exact client submodules included. OCI/profile metadata agrees
with the actual executable's embedded full40-character version and release;
its SHA256 is recorded. Help and final-container dynamic linking pass. Build
and runtime receipts are in docs/reviews/native-pq022/shipping.json. The image
is available for our independent full-network acceptance; no official/public
devnet or whole-page final acceptance is claimed at this stage.

## 2026-12-09: Actual native IL stream reveals a retained explorer gap

The actual native network's IL producer emitted events with real1556-byte
SDK022 signatures. Dora logged `incorrect length1556 for signature`: the SSE
IL parser still uses the96-byte BLS event struct. Its current cache dedup/crash
copy/slot-meta records also assume that fixed signature. A length-only decode
relaxation or truncated/fabricated BLS projection would lose authentication and
conflate distinct signed lists. Complete native event/retained representation
and page qualification remain required. Old IL evaluation also labels Frame
transactions exempt; that rule must remain historical and cannot describe the
private native mode5 IL policy. The real CLs reached the same native slot148
but execution envelope publication is under a separate CL repair, leaving both
EL heads0. No full explorer or whole-devnet acceptance is claimed.

## 2026-12-09: Complete observed IL authentication transport and local storage

The IL stream now carries a separate explorer record with the complete signature,
using the event version and disjoint96/2404/1556-byte families. Original BLS
events still use the original decoder. Every dispatcher/cache consumer retains
the actual bytes; native signatures are never projected into BLS signatures.
Historical crash copies retain exact old signed-list SSZ. New PIL1 crash copies
retain full XMSS authentication and the unchanged unsigned message. Slot metadata
uses a separate section10 only when native authentication is present, preserving
old section4 bytes and mixed-list ordering/evaluations. Cache keys and merge
ownership keep distinct signatures and both observers' offsets. Partial reads and
malformed/ambiguous native formats are tested. Root/old fixture values are unchanged.

All five affected package suites pass, including new family/boundary/cache/crash/
retained/merge controls, and the actual explorer target builds locally. The sole
old evaluator fixture adjustment wraps its unchanged BLS data in the new record.
This qualifies byte retention, not independent signature verification or whole
explorer acceptance. Signature-family/leaf display, native Frame IL evaluation,
native bid stream review, broad/race/lint checks and exact shipping/live page
qualification remain open. The current live network still runs the older explorer
image until that acceptance is complete.

## 2026-12-09: Native IL byte facts and profile-specific evaluation

The IL view now retains and displays signature family, complete size, byte hash
and actual carried leaf (including nonempty leaf-zero signatures). These are
public byte facts, not independent verification. Page-cache SSZ optional tagging
is covered by the unchanged repository-wide compatibility test. Native transaction
IDs in cache/evaluation use the existing witness-bound native decoder and five
unchanged independent latest8141 vectors; historical identities stay unchanged.

Actual inclusion and parent inclusion take priority. An omitted native Frame is
not granted the historical account-nonce exemption: it is explicitly unknown
until keyed-nonce/frame execution and authenticated dependency appendability can
be determined. This is an explorer limitation, not an EL INVALID/valid verdict.
The new status survives metadata persistence, cannot become satisfied merely
from an account-state lookup, and leaves historical outcomes unchanged.

Native content equivocation is scoped by dependent root, matching the CL store.
Different signatures/leaves over the same exact unsigned content remain distinct
wire evidence without false equivocation. Conflicting content on one branch is
flagged; another branch remains independently evaluated. Both service presentation
and evaluator behavior have regressions, while all original assertions/root
fixtures remain unchanged.

All six affected package suites, the entire repository race suite, whole-repo
vet and staticcheck pass; the real explorer target builds locally. The broad
checks caught a missing optional cache tag and an unused historical decode wrapper;
the production tag and explicit legacy decode dispatch are fixed without changing
the tests. Actual source-bound shipping/native SSE/page acceptance and native bid
authentication retention remain pending. The stopped nine-service devnet retains
all histories/fences; its explorer still uses the old shipping image.

Exact codef6e2ce0d and all successful/failed local attempts are recorded in
`docs/reviews/native-inclusionlists-20261209/component.json`. Native schema/root
values and historical assertions remain unchanged. This local evidence does not
stand in for the pending native bid stream, actual source-bound deployment,
all-page validation or hosted checks.

Native bid SSE decoding still falls back from96-byte BLS to2404-byte XMSS and
then discards the signature;1556-byte native bids are unhandled. Closing this
transport/evidence gap without changing legacy bid keys, metadata or roots.
Full native devnet/finality/8288 acceptance remains in progress.

Native builder-bid events now preserve BLS96, historical XMSS2404 and native
XMSS1556 authentication plus bounded original signed JSON. An additive SQL
observation table retains each signed variant/client and the earliest offset,
with signed-slot/signature/wire-hash consistency checks; legacy bid metadata
and highest-bid keys are unchanged. The slot bid view shows public family/size/
carried-leaf/hash facts, with a bounded paginated JSON download retaining the
full signed object. DB failures remain explicit, leaf0 is not empty, and no
independent signature verification is inferred. Slot frontend cache is v4.

All affected packages and the full repository race suite pass, with go vet,
staticcheck and actual explorer build passing. New tests cover legacy/native
event families, malformed/oversized/version controls, retained variants/earliest
observers/pagination, SQL close/reopen, public JSON and rendered leaf0/escaping.
No expected roots or prover settings changed. New production deployment and
whole-devnet/builder/finality acceptance are still pending.

Production Dora48affe911ac4 builds from the real Dockerfile (including UI),
passes actual binary source/release/hash and dynamic-link/help smoke, and is
deployed on the retained native network. The additive observation migration
passes on the real explorer.sqlite; old45 unfinalized blocks and retained
bodies restore normally. Complete pre-upgrade explorer data is privately
backed up (SHA256 fa3982f392522741a72feeea9b3f69d41cf2672c011dfc4158c3bba40c67dfac).
Public component/shipping/attempt evidence is retained under
`docs/reviews/native-bid-authentication-20261209`. Initial CLI environment/network
failures remain recorded; no failed attempt is counted as acceptance. All-page
native audit, actual finalized-builder signed-bid observations and whole network
acceptance remain open.

The real native11-case transaction workload and paired negative controls pass.
Dora's existing all-page auditor still hardcodes historical slot363 and
bootstrap/transactions.json; adapt it with an explicit native-campaign path,
without altering old evidence or misusing an SDK019 verifier on native022
proofs. Network is safely stopped for CL gossip completion qualification.

The read-only surface auditor now accepts --native and binds its fixtures to
our successful SDK022 workload/GVR. It selects real transaction IDs, sender,
slot/root and the actual consensus epoch length, replacing historical slot363
only in this explicit mode. The old path remains unchanged. All7 auditor/health
unit cases pass; actual all-page HTTP execution awaits the CL restart.

Added a read-only native022 detailed-material auditor requiring both actual
functional reports and prior genuine SDK block/proposer verification. It binds
all displayed nonce/key/ASSERT/recent-root facts, dependency unions, proof and
wire downloads, headers, signed bid/envelope bytes and PQ request counts to
retained dual-EL/CL canonical objects. It includes the actual builder registration
block when its genuine audit exists. No signing/proving jobs run; crypto authority
comes from exact bytes matching the already SDK-qualified artifacts. All10
auditor/health unit cases pass normally and under -O, including leaf0/empty,
legacy-family rejection and uint64 nonce precision. Actual HTTP audit awaits
CL restart and the new multi-claim runtime gate.
Native PQ PTC view correctness: add an optional, profile-gated original-message
SSE stream, durable signed variants and separate observers with earliest receive
offsets. Native same-slot views in the existing PTC API, slot tab and PQC block
page replace the misleading empty legacy embedded-aggregate presentation.
Exact fork membership is resolved without substituting canonical duties for
an unavailable orphan committee. Counts describe observed seats on the bounded
page only, never inferred non-voters, participation or consensus validity.
Original1556-byte signatures, carried leaf0, full public JSON and conflicting
vote flags remain distinguishable; changing leaves alone is not a conflict.
Affected complete Go package suites pass, including SQL close/reopen, pagination,
cross-root/field rejection, unknown/missing membership, template escaping and the
actual extended-SSZ frontend cache round trip. Initial missing-partial/template
and test-codec configuration failures are retained. Full race/vet/staticcheck,
shipping and actual native PTC SDK/runtime/restart checks continue before release.
No old profile, expected root, prover or signer-history implementation changes.
Native live display audit follow-up: the first canonical envelope comparison
finds only EIP55 checksum case versus lowercase for fee_recipient; its20 bytes
and all signatures/proofs/fields agree. Compare consensus hex values as exact
bytes while retaining leading bytes, list order, numeric types and every field.
Add changed-signature/leading-byte/field/malformed-hex controls; retain the first
failed audit and rerun all real native material downloads. No expected root or
runtime codec/prover change is involved. Real native PTC516 observations from
both nodes already pass genuine SDK verification and all three mutation controls;
all8 actual committee positions vote payload-present.

## Public-01 Frame ID verification (2026-12-23)

The execution indexer now checks type 6 transactions on `eth2030-8288-p0-v6` with the seven-field P0 wire and the existing profile transaction ID function. It retains the reported hash for receipt joins and distinguishes incomplete RPC data from a derived ID mismatch. Other profiles and ordinary transactions keep the generic re-encoding check.

Replayed the full transaction lists from public-01 blocks 17773 and 17781. The generic check disagreed on 32 of 32 transactions. All 32 P0 IDs matched. The earlier 11607 receipt sample, seven pinned vectors, changed hash, target, incomplete field and ordinary contract creation tests passed. The UI and explorer built, all 27 Go test packages passed with and without the race detector. Deployment and live log confirmation are pending.
