# yq fork preservation during the upstream PQ integration

The merge retains yq eth2030 and its existing Heze inclusion-history branch at
12a0198f as ancestors. Upstream PQ 00c592f9 supplies the maintained fork-agnostic
indexer, payload envelopes, PQ key registry, committee rotation, telemetry views,
Frame execution indexing and inclusion-list evaluation. The historical beacon
client remains pinned at go-eth2-client/79989d2; the new module path has a separate
pq-go-eth2-client submodule. Do not replace the former with the latter.

| Original capability | Integrated implementation and verification |
| --- | --- |
| Type-6 and Native AA identity/sender display | Maintained txtypes adapters preserve the node's reported identity; real private PQ RPC and Native AA regression tests verify this. Type 5 retains its UI name. |
| Current private Frame fees and receipts | Explicit nested-fee and frameResults presentation adapters preserve sender, nonce, budget, five frame outcomes and execution/state gas. The actual finalized transaction/receipt are public regression inputs. |
| Gloas/Heze execution data | Maintained payload-envelope resolution and native EL fallback supersede the old synthetic Type-2 conversion; receipt matching remains by reported hash. Existing upstream loader, receipt, frame and transaction tests remain active. |
| Heze root-specific inclusion history | Original schema, validation, raw Beacon RPC and immutable fork-root persistence remain. The original database restart/alternate-root test passes with the actual sqlite3 driver. The retained UI has its own tab, avoiding collision with modern live IL views. |
| Historical SourceJSON storage | Original versioned reader/writer APIs and SourceJSON regression test remain in legacy_block_helper.go, using the original client submodule. Incompatible JSON cannot be forced into synthesized SSZ. |
| Original FOCIL cache API | InclusionListIndexer and GetInclusionListIndexer remain available with the historical types; current Heze block access is adapted to the new agnostic representation. Maintained modern IL caches coexist. |
| Alternate EIP7805 fork configuration names | Typed spec parsing retains the aliases, resolving them before the maintained fork selectors. A regression test verifies both fork selection and propagation of the private current-profile selector into SSZ hashing. |
| Execution time/fallback provider integration | The original execution provider API and snooper implementation remain. Modern payload/envelope indexing supplies the ordinary current path. |

All existing tests are retained. SSZ page-cache count fields use explicit uint64
widths; converting the historical positive counts does not change their JSON
values or any consensus root. The historical client and its public JSON fixture
remain independently usable. Importing every historical explorer database format
through the modern agnostic indexer is a separate migration qualification; this
fresh-genesis campaign does not claim that untested migration.

Current PQ SSZ is selected only by pq8288-87000095-sighash-v1 and tested against
real CL-provided roots, with separate historical schemas. This is not unmodified
devnet-3 single-layer compatibility. No retired FOCIL rule is re-enabled on the
current PQ consensus profile.
