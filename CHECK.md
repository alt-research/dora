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
