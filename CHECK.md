# Current PQ explorer integration

- [ ] Preserve the yq eth2030 fork and the complete 12a0198f Heze inclusion-history feature.
- [ ] Integrate the maintained upstream PQ indexer and current-profile SSZ client.
- [ ] Retain Native AA/Frame transaction identifiers, senders and UI support.
- [ ] Retain old Heze/FOCIL persistence, source JSON and execution data paths.
- [ ] Run unit tests and build locally without skips or root fixture changes.
- [ ] Index the actual running private network and inspect slots/transactions/finality.
- [ ] Commit independently; publish exact source pins and outstanding limitations.

- [x] Fix live genesis zero-parent backfill and private payload dependency-proof decoding.
- [x] Retain both independently pinned client modules and all original history/FOCIL regression tests.
- [x] Run race tests, vet, staticcheck, API generation and frontend production build locally.
- [x] Initialize both submodules in every hosted checkout and retain eth2030 PR coverage.
- [ ] Accept real envelope/transaction indexing and transaction pages on the unchanged live network.
- [ ] Pass hosted checks and merge normally into eth2030.

## Follow-up from the full live campaign

- [x] Reproduce the late-envelope slot repair failure against the original SQL with a real database regression.
- [x] Fill execution fields when an envelope arrives later, preserving known payload fields and live metadata through header-only writes.
- [x] Read EIP-7732 in full and distinguish a committed bid from revealed transaction inclusion, retaining orphaned revealed payload history.
- [x] Decode actual private nested frame limits and retain the node-reported total gas budget rather than recomputing another draft's pricing.
- [x] Preserve exact private RLP and use confirmed matching RPC fields only for the explicitly selected private display profile.
- [x] Run all module race tests, vet, staticcheck and actual multiwallet fixture regressions without changing existing expectations.
- [ ] Rebuild the native image, prove the original slot row repairs in place, and independently reindex the entire chain while retaining the previous explorer data.
- [ ] Pass applicable hosted checks and merge normally into eth2030.

## Independent PQ genesis epoch-zero precalculation

- [x] Reproduce the live nonexistent zero-root parent lookup at epoch zero.
- [x] Preserve genesis-derived statistics and positive-epoch cached duties.
- [ ] Run unchanged unit/race/build checks and publish an English PR after CI.

- [x] Pass uncached full normal/race Go suites, vet, native build, exact CI staticcheck@latest and unchanged API-doc generation; build real production UI and source Docker image.
- [x] Deploy the fixed image on the independent128-validator PQ network after preserving complete explorer SQLite/Pebble data; final transaction inventory is audited separately by the campaign.
