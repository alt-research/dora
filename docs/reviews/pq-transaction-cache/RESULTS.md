# Fresh-genesis transaction cache recovery

An actual transaction overview queried while pending retained a zero beacon root and no PQ evidence link for the EL fallback's 30-minute lifetime. The same transaction on a newly requested frames tab resolved its real canonical PQ block. The before/after records use exactly the same overview URL.

The cache now caps missing-receipt, unfinalized and unresolved-root views at five seconds, retaining shorter source TTLs. Longer historical TTLs require an actual finalized receipt and a nonzero 32-byte beacon root. The cache namespace changes to v3 so already-stale v2 entries do not survive deployment. No index history, consensus roots or cryptographic expectations change.

Implementation source65855a49 is based on maintained eth2030 source5ad555c2; both client submodule pins and all existing PQ features are preserved. Local full Go race, vet, seven theme tests, five audit tooling controls and the bounded Docker build pass. Tests cover early queries, receipt-before-beacon indexing, reorgable inclusion, invalid zero-root evidence, a shorter TTL and the finalized transition.

Only the new independent devnet's Dora was upgraded. The prior process exited0; its entire SQLite/Pebble directory was cold-copied and every file hash matched. SQLite integrity passed, preserving241 transaction-inclusion rows and280 slot rows. Both EL/CL networks, keys and genesis stayed unchanged.

After deployment, all144 transaction detail pages link their exact canonical PQ evidence. Independent public proof/header/wire/claim/download checks cover54 canonical payloads (53 aggregates and1 inline),8359424 aggregate bytes and6 losing payloads. Three historical index hints differ from authoritative EL mapping; these are explicitly reported separately, not rewritten or represented as consensus failures. Cross-page audit verifies128 validator keys/VRF fields,144 canonical fees,97 orphaned inclusions and3 wallet balances. Native proof verification is the separate complete EL campaign; the public explorer audit does not pretend to run that verifier.

The full independent network evidence is maintained in the EL post197 report. Applicable hosted checks must pass on the final PR head before delivery.
