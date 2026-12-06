# Current PQ explorer integration

The source starts from yq's eth2030 fork, fast-forwarded to its existing
feat/heze-inclusion-history branch at 12a0198f. The original submodule and
Frame/FOCIL/history implementations are preserved. Upstream PQ at 00c592f9 uses
the modern fork-agnostic client API, so integrating it requires an explicit
preservation review rather than replacing the fork wholesale.

The stock PQ image fails current fe2a31bd SSZ. Separately typed current views in
the native Go beacon client now round-trip real CL block/state SSZ and JSON,
matching the unchanged node-provided roots. Explorer integration remains pending.
