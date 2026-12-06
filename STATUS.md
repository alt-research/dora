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
